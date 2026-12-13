package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/gen/yari/v1/yariv1connect"
	brokerclient "github.com/synapsbranch-ux/yari.run/internal/broker/client"
	"github.com/synapsbranch-ux/yari.run/internal/broker/keys"
	"github.com/synapsbranch-ux/yari.run/internal/broker/server"
	"github.com/synapsbranch-ux/yari.run/internal/broker/store"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbtest"
)

// newBrokerHarness runs the API against a real credential broker (real Postgres role, real
// OpenBao Transit).
func newBrokerHarness(t *testing.T) *harness {
	t.Helper()
	addr, token := os.Getenv("YARI_TEST_OPENBAO_ADDR"), os.Getenv("YARI_TEST_OPENBAO_TOKEN")
	if addr == "" || token == "" {
		t.Skip("YARI_TEST_OPENBAO_ADDR and YARI_TEST_OPENBAO_TOKEN are not set")
	}
	require.NoError(t, keys.EnsureTransitKey(context.Background(), addr, token, "transit", "yari-api-test"))
	w, err := keys.NewOpenBao(addr, "transit", "yari-api-test", token)
	require.NoError(t, err)
	const apiToken = "api-token-for-the-connections-test-000000"
	srv := server.New(&store.Store{Pool: dbtest.BrokerPool(t), Envelope: &keys.Envelope{W: w}},
		map[string]string{apiToken: server.CallerAPI}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	bc, err := brokerclient.New(ts.URL, apiToken)
	require.NoError(t, err)
	return newHarnessWith(t, bc)
}

func TestConnectionsLifecycle(t *testing.T) {
	h := newBrokerHarness(t)
	ctx := context.Background()
	o := dbtest.SeedOrg(t, h.pool)
	owner := h.as(asUser(o.Subject)).Conn
	dev := dbtest.AddMember(t, h.pool, o, "developer", "workspace", o.WorkspaceID)
	viewer := dbtest.AddMember(t, h.pool, o, "viewer", "organization", o.ID)
	const secret = "vercel-token-abc123"

	create := func(c yariv1connect.ConnectionServiceClient, ws, provider, method string) (*connect.Response[yariv1.CreateConnectionResponse], error) {
		return c.CreateConnection(ctx, connect.NewRequest(&yariv1.CreateConnectionRequest{
			OrganizationId: o.ID.String(), WorkspaceId: ws, Provider: provider, Name: "Vercel team",
			AuthMethod: method, Secret: secret,
		}))
	}

	_, err := create(h.as(asUser(dev.Subject)).Conn, o.WorkspaceID.String(), "vercel", "token")
	require.Equal(t, connect.CodePermissionDenied, code(err), "developers use Connections, they do not manage them")
	_, err = create(owner, "", "aws", "token")
	require.Equal(t, connect.CodeInvalidArgument, code(err))
	_, err = create(owner, "", "vercel", "project_token")
	require.Equal(t, connect.CodeInvalidArgument, code(err))

	res, err := create(owner, o.WorkspaceID.String(), "vercel", "token")
	require.NoError(t, err)
	c := res.Msg.Connection
	require.Equal(t, o.WorkspaceID.String(), c.WorkspaceId)
	require.NotContains(t, res.Msg.String(), secret)

	_, err = create(owner, o.WorkspaceID.String(), "vercel", "token")
	require.Equal(t, connect.CodeAlreadyExists, code(err))

	// The developer on that workspace sees it; a viewer of the organization does not.
	list, err := h.as(asUser(dev.Subject)).Conn.ListConnections(ctx, connect.NewRequest(&yariv1.ListConnectionsRequest{OrganizationId: o.ID.String()}))
	require.NoError(t, err)
	require.Len(t, list.Msg.Connections, 1)
	require.NotContains(t, list.Msg.String(), secret)
	list, err = h.as(asUser(viewer.Subject)).Conn.ListConnections(ctx, connect.NewRequest(&yariv1.ListConnectionsRequest{OrganizationId: o.ID.String()}))
	require.NoError(t, err)
	require.Empty(t, list.Msg.Connections)

	rot, err := owner.RotateConnection(ctx, connect.NewRequest(&yariv1.RotateConnectionRequest{ConnectionId: c.Id, Secret: "vercel-token-new"}))
	require.NoError(t, err)
	require.False(t, rot.Msg.Connection.RotatedAt.AsTime().Before(c.RotatedAt.AsTime()))

	_, err = h.as(asUser(dev.Subject)).Conn.DeleteConnection(ctx, connect.NewRequest(&yariv1.DeleteConnectionRequest{ConnectionId: c.Id}))
	require.Equal(t, connect.CodePermissionDenied, code(err))
	_, err = owner.DeleteConnection(ctx, connect.NewRequest(&yariv1.DeleteConnectionRequest{ConnectionId: c.Id}))
	require.NoError(t, err)
	list, err = owner.ListConnections(ctx, connect.NewRequest(&yariv1.ListConnectionsRequest{OrganizationId: o.ID.String()}))
	require.NoError(t, err)
	require.Empty(t, list.Msg.Connections)

	actions := strings.Join(auditActions(t, h.pool, o.ID), " ")
	for _, a := range []string{"connection.create", "connection.rotate", "connection.delete"} {
		require.Contains(t, actions, a)
	}
}

func TestConnectionWritesNeedTheBroker(t *testing.T) {
	h := newHarness(t)
	o := dbtest.SeedOrg(t, h.pool)
	_, err := h.as(asUser(o.Subject)).Conn.CreateConnection(context.Background(), connect.NewRequest(&yariv1.CreateConnectionRequest{
		OrganizationId: o.ID.String(), Provider: "railway", Name: "Railway", AuthMethod: "token", Secret: "x",
	}))
	require.Equal(t, connect.CodeUnavailable, code(err))
}
