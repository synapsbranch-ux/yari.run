package server_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/synapsbranch-ux/yari.run/internal/broker/client"
	"github.com/synapsbranch-ux/yari.run/internal/broker/keys"
	"github.com/synapsbranch-ux/yari.run/internal/broker/server"
	"github.com/synapsbranch-ux/yari.run/internal/broker/store"
	"github.com/synapsbranch-ux/yari.run/internal/db"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbtest"
)

const (
	apiToken    = "api-service-token-for-tests-0000000000"
	workerToken = "worker-service-token-for-tests-000000000"
	providerTok = "rw-provider-token-7f3a9c"
)

type harness struct {
	org      dbtest.Org
	planID   uuid.UUID
	api      *client.Client
	worker   *client.Client
	logs     *bytes.Buffer
	upstream *httptest.Server
	seen     chan *http.Request
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	addr, token := os.Getenv("YARI_TEST_OPENBAO_ADDR"), os.Getenv("YARI_TEST_OPENBAO_TOKEN")
	if addr == "" || token == "" {
		t.Skip("YARI_TEST_OPENBAO_ADDR and YARI_TEST_OPENBAO_TOKEN are not set")
	}
	appPool, brokerPool := dbtest.Pool(t), dbtest.BrokerPool(t)
	ctx := context.Background()
	require.NoError(t, keys.EnsureTransitKey(ctx, addr, token, "transit", "yari-server-test"))
	w, err := keys.NewOpenBao(addr, "transit", "yari-server-test", token)
	require.NoError(t, err)

	h := &harness{org: dbtest.SeedOrg(t, appPool), logs: &bytes.Buffer{}, seen: make(chan *http.Request, 10)}
	planID := db.NewID()
	h.planID = planID
	require.NoError(t, db.WithTenant(ctx, appPool, h.org.ID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := dbsqlc.New(tx).CreatePlan(ctx, dbsqlc.CreatePlanParams{
			ID: planID, OrganizationID: h.org.ID, EnvironmentID: h.org.DevEnvID, CreatedBy: h.org.PrincipalID,
			Status: "applying", Changes: []byte("[]"), Risk: "low",
		})
		return err
	}))

	// A stand-in for the provider API, over TLS like the real one. It echoes the credential it
	// received so the test can prove the broker redacts it on the way back.
	h.upstream = httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		h.seen <- r
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(rw, r, "https://evil.invalid/steal", http.StatusFound)
		case "/echo":
			rw.Header().Set("Set-Cookie", "session=1")
			rw.Header().Set("X-Yari-Broker-Error", "spoofed")
			_, _ = io.WriteString(rw, "you sent "+r.Header.Get("Authorization")+" and "+string(body))
		default:
			_, _ = io.WriteString(rw, `{"data":{"me":{"name":"ok"}}}`)
		}
	}))
	t.Cleanup(h.upstream.Close)
	upstreamURL, _ := url.Parse(h.upstream.URL)

	st := &store.Store{Pool: brokerPool, Envelope: &keys.Envelope{W: w}}
	srv := server.New(st, map[string]string{apiToken: server.CallerAPI, workerToken: server.CallerWorker},
		slog.New(slog.NewJSONHandler(h.logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	srv.Allow = map[string][]string{"railway": {upstreamURL.Host}, "vercel": {"api.vercel.com"}}
	upstreamClient := h.upstream.Client()
	upstreamClient.CheckRedirect = srv.Upstream.CheckRedirect
	srv.Upstream = upstreamClient
	broker := httptest.NewServer(srv.Handler())
	t.Cleanup(broker.Close)

	h.api, err = client.New(broker.URL, apiToken)
	require.NoError(t, err)
	h.worker, err = client.New(broker.URL, workerToken)
	require.NoError(t, err)
	return h
}

func (h *harness) providerClient(l *client.Lease) *http.Client {
	return &http.Client{Transport: l.Transport()}
}

func TestForwardInjectsCredentialAndRedacts(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	_, err := h.worker.CreateConnection(ctx, client.CreateConnectionRequest{
		OrganizationID: h.org.ID, PrincipalID: h.org.PrincipalID, Provider: "railway", Name: "Railway",
		AuthMethod: "token", Secret: providerTok,
	})
	require.ErrorIs(t, err, client.ErrUnauthorized, "only the API stores Connections")

	conn, err := h.api.CreateConnection(ctx, client.CreateConnectionRequest{
		OrganizationID: h.org.ID, PrincipalID: h.org.PrincipalID, Provider: "railway", Name: "Railway",
		AuthMethod: "token", Secret: providerTok,
	})
	require.NoError(t, err)
	require.Equal(t, "railway", conn.Provider)

	_, err = h.api.CreateConnection(ctx, client.CreateConnectionRequest{
		OrganizationID: h.org.ID, PrincipalID: h.org.PrincipalID, Provider: "railway", Name: "Again",
		AuthMethod: "token", Secret: "x",
	})
	require.ErrorIs(t, err, client.ErrConflict)

	lease, err := h.worker.IssueLease(ctx, client.LeaseRequest{
		OrganizationID: h.org.ID, PlanID: h.planID, Provider: "railway", Operation: store.OpApply,
	})
	require.NoError(t, err)
	hc := h.providerClient(lease)

	// A normal call: the provider sees the bearer token, the worker sees only the response.
	resp, err := hc.Post(h.upstream.URL+"/graphql/v2", "application/json", strings.NewReader(`{"query":"{ me { name } }"}`))
	require.NoError(t, err)
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.JSONEq(t, `{"data":{"me":{"name":"ok"}}}`, string(body))
	got := <-h.seen
	require.Equal(t, "Bearer "+providerTok, got.Header.Get("Authorization"))
	require.Empty(t, got.Header.Get(client.HeaderLease), "the lease secret never reaches the provider")
	require.Empty(t, got.Header.Get(client.HeaderForwardURL))

	// A provider that echoes the token: the response is redacted.
	resp, err = hc.Post(h.upstream.URL+"/echo", "text/plain", strings.NewReader("payload"))
	require.NoError(t, err)
	body, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	<-h.seen
	require.Equal(t, "you sent Bearer [redacted] and payload", string(body))
	require.Empty(t, resp.Header.Get("Set-Cookie"))

	// A redirect is returned, not followed, so the credential never goes to another host.
	resp, err = hc.Get(h.upstream.URL + "/redirect")
	require.ErrorContains(t, err, "evil.invalid", "the provider HTTP client may follow it, but only through the broker")
	if resp != nil {
		_ = resp.Body.Close()
	}
	<-h.seen
	require.Empty(t, h.seen, "the broker made no request to the redirect target")

	// Hosts outside the provider's allowlist are refused.
	_, err = hc.Get("https://api.vercel.com/v9/projects")
	require.ErrorContains(t, err, "destination host is not allowed")

	// Requests that try to bring their own credential are refused before leaving the worker.
	req, _ := http.NewRequest(http.MethodGet, h.upstream.URL+"/graphql/v2", nil)
	req.Header.Set("Authorization", "Bearer other")
	_, err = hc.Do(req)
	require.ErrorContains(t, err, "must not carry credentials")

	// Revoking the plan's leases stops forwarding at once.
	require.NoError(t, h.worker.RevokePlanLeases(ctx, h.org.ID, h.planID))
	_, err = hc.Get(h.upstream.URL + "/graphql/v2")
	require.ErrorContains(t, err, "lease is unknown, expired or revoked")

	// Nothing secret was logged.
	logs := h.logs.String()
	require.Contains(t, logs, `"msg":"forwarded"`)
	for _, secret := range []string{providerTok, apiToken, workerToken} {
		require.NotContains(t, logs, secret)
	}
	require.NotContains(t, logs, "yl_", "no lease secret in logs")
}

func TestRailwayProjectToken(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	_, err := h.api.CreateConnection(ctx, client.CreateConnectionRequest{
		OrganizationID: h.org.ID, WorkspaceID: h.org.WorkspaceID, PrincipalID: h.org.PrincipalID,
		Provider: "railway", Name: "Railway project", AuthMethod: "project_token", Secret: providerTok,
	})
	require.NoError(t, err)
	lease, err := h.worker.IssueLease(ctx, client.LeaseRequest{
		OrganizationID: h.org.ID, WorkspaceID: h.org.WorkspaceID, PrincipalID: h.org.PrincipalID,
		Provider: "railway", Operation: store.OpObserve,
	})
	require.NoError(t, err)
	resp, err := h.providerClient(lease).Get(h.upstream.URL + "/graphql/v2")
	require.NoError(t, err)
	_ = resp.Body.Close()
	got := <-h.seen
	require.Equal(t, providerTok, got.Header.Get("Project-Access-Token"))
	require.Empty(t, got.Header.Get("Authorization"))
}

func TestUnknownProviderAndBadCallers(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	_, err := h.api.CreateConnection(ctx, client.CreateConnectionRequest{
		OrganizationID: h.org.ID, PrincipalID: h.org.PrincipalID, Provider: "aws", Name: "AWS",
		AuthMethod: "token", Secret: "x",
	})
	require.ErrorIs(t, err, client.ErrBadRequest)

	bad, err := client.New(h.api.BaseURL, "not-a-service-token")
	require.NoError(t, err)
	_, err = bad.IssueLease(ctx, client.LeaseRequest{OrganizationID: h.org.ID, PlanID: h.planID, Provider: "railway", Operation: "apply"})
	require.ErrorIs(t, err, client.ErrUnauthorized)

	_, err = h.worker.IssueLease(ctx, client.LeaseRequest{OrganizationID: h.org.ID, PlanID: h.planID, Provider: "railway", Operation: "apply"})
	require.ErrorIs(t, err, client.ErrNoConnection)
}
