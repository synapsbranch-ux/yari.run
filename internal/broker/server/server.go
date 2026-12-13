// Package server is the HTTP interface of the credential broker. It runs only inside cmd/broker,
// on the private network. Callers are services (the API, the worker), each with its own token.
//
// Nothing here logs a header, a body, a lease secret or a token. Errors returned to callers carry
// a code and a fixed message.
package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/synapsbranch-ux/yari.run/internal/broker/client"
	"github.com/synapsbranch-ux/yari.run/internal/broker/keys"
	"github.com/synapsbranch-ux/yari.run/internal/broker/store"
)

// Service names a calling service. A lease is bound to the service that asked for it.
const (
	CallerAPI    = "api"
	CallerWorker = "worker"
)

// Limits.
const (
	maxJSONBody    = 1 << 20
	maxForwardBody = 32 << 20
)

// AllowedHosts is the destination allowlist per provider (threat T2). Requests are forwarded over
// HTTPS only, to these exact hosts.
var AllowedHosts = map[string][]string{
	"railway":  {"backboard.railway.com"},
	"vercel":   {"api.vercel.com"},
	"supabase": {"api.supabase.com"},
}

// Server serves the broker API.
type Server struct {
	Store *store.Store
	// Callers maps each service token to its service name.
	Callers map[string]string
	// Allow is the destination allowlist; AllowedHosts when nil.
	Allow map[string][]string
	// Upstream sends forwarded requests. It must not follow redirects; New sets that up.
	Upstream *http.Client
	Log      *slog.Logger
}

// New returns a server with an upstream client that never follows redirects, so a provider
// cannot bounce a credentialed request to another host.
func New(st *store.Store, callers map[string]string, log *slog.Logger) *Server {
	return &Server{
		Store:   st,
		Callers: callers,
		Upstream: &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		Log: log,
	}
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.Handle("POST /v1/connections", s.only(s.createConnection, CallerAPI))
	mux.Handle("PUT /v1/connections/{id}/secret", s.only(s.rotateConnection, CallerAPI))
	mux.Handle("POST /v1/leases", s.only(s.issueLease, CallerAPI, CallerWorker))
	mux.Handle("POST /v1/plans/{id}/revoke-leases", s.only(s.revokePlanLeases, CallerAPI, CallerWorker))
	mux.Handle(client.ForwardPath, s.only(s.forward, CallerAPI, CallerWorker))
	return mux
}

type callerKey struct{}

func callerOf(ctx context.Context) string { s, _ := ctx.Value(callerKey{}).(string); return s }

// only authenticates the calling service and checks it may use the route.
func (s *Server) only(h http.HandlerFunc, allowed ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller := s.authenticate(r.Header.Get("Authorization"))
		ok := false
		for _, a := range allowed {
			ok = ok || caller == a
		}
		if !ok {
			writeError(w, http.StatusUnauthorized, client.CodeUnauthorized, "caller is not allowed")
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), callerKey{}, caller)))
	})
}

func (s *Server) authenticate(header string) string {
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || token == "" {
		return ""
	}
	found := ""
	for t, name := range s.Callers {
		// Compare against every token so timing does not reveal which one matched.
		if subtle.ConstantTimeCompare([]byte(t), []byte(token)) == 1 {
			found = name
		}
	}
	return found
}

func (s *Server) createConnection(w http.ResponseWriter, r *http.Request) {
	var in client.CreateConnectionRequest
	if !readJSON(w, r, &in) {
		return
	}
	secret := []byte(in.Secret)
	in.Secret = ""
	if _, ok := s.allow()[in.Provider]; !ok {
		keys.Wipe(secret)
		writeError(w, http.StatusBadRequest, client.CodeBadRequest, "provider is not supported by the broker")
		return
	}
	c, err := s.Store.CreateConnection(r.Context(), store.NewConnection{
		OrganizationID: in.OrganizationID,
		WorkspaceID:    uuid.NullUUID{UUID: in.WorkspaceID, Valid: in.WorkspaceID != uuid.Nil},
		Provider:       in.Provider, Name: in.Name, AuthMethod: in.AuthMethod, Secret: secret,
		PrincipalID: in.PrincipalID,
	})
	if err != nil {
		s.storeError(w, r, "create connection", err)
		return
	}
	writeJSON(w, http.StatusCreated, client.Connection{
		ID: c.ID, OrganizationID: c.OrganizationID, WorkspaceID: c.WorkspaceID.UUID, Provider: c.Provider,
		Name: c.Name, AuthMethod: c.AuthMethod, CreatedAt: c.CreatedAt,
	})
}

func (s *Server) rotateConnection(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, client.CodeBadRequest, "invalid connection id")
		return
	}
	var in client.RotateConnectionRequest
	if !readJSON(w, r, &in) {
		return
	}
	secret := []byte(in.Secret)
	in.Secret = ""
	if err := s.Store.RotateConnection(r.Context(), in.OrganizationID, id, in.PrincipalID, secret); err != nil {
		s.storeError(w, r, "rotate connection", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) issueLease(w http.ResponseWriter, r *http.Request) {
	var in client.LeaseRequest
	if !readJSON(w, r, &in) {
		return
	}
	if _, ok := s.allow()[in.Provider]; !ok {
		writeError(w, http.StatusBadRequest, client.CodeBadRequest, "provider is not supported by the broker")
		return
	}
	l, err := s.Store.IssueLease(r.Context(), store.LeaseRequest{
		OrganizationID: in.OrganizationID, PlanID: in.PlanID, WorkspaceID: in.WorkspaceID,
		PrincipalID: in.PrincipalID, Provider: in.Provider, Operation: in.Operation,
		Caller: callerOf(r.Context()), TTL: time.Duration(in.TTLSeconds) * time.Second,
	})
	if err != nil {
		s.storeError(w, r, "issue lease", err)
		return
	}
	s.Log.Info("lease issued", "lease_id", l.ID, "provider", l.Provider, "operation", in.Operation, "caller", callerOf(r.Context()))
	writeJSON(w, http.StatusCreated, client.LeaseResponse{ID: l.ID, Secret: l.Secret, Provider: l.Provider, ExpiresAt: l.ExpiresAt})
}

func (s *Server) revokePlanLeases(w http.ResponseWriter, r *http.Request) {
	planID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, client.CodeBadRequest, "invalid plan id")
		return
	}
	var in client.RevokePlanLeasesRequest
	if !readJSON(w, r, &in) {
		return
	}
	if err := s.Store.RevokePlanLeases(r.Context(), in.OrganizationID, planID); err != nil {
		s.storeError(w, r, "revoke leases", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) allow() map[string][]string {
	if s.Allow != nil {
		return s.Allow
	}
	return AllowedHosts
}

func (s *Server) hostAllowed(provider, host string) bool {
	for _, h := range s.allow()[provider] {
		if strings.EqualFold(h, host) {
			return true
		}
	}
	return false
}

// hopHeaders are never copied in either direction. Credential headers are never accepted from
// the caller, and cookies are never passed back.
var (
	hopHeaders = []string{"Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "Proxy-Connection",
		"Te", "Trailer", "Transfer-Encoding", "Upgrade"}
	requestDrop  = []string{"Authorization", "Cookie", "Project-Access-Token", "Team-Access-Token", "X-Forwarded-For", "Forwarded"}
	responseDrop = []string{"Set-Cookie", "Content-Length"}
)

// forward sends one provider request with the lease's credential (threat model section 3).
func (s *Server) forward(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	target, err := url.Parse(r.Header.Get(client.HeaderForwardURL))
	if err != nil || target.Scheme != "https" || target.User != nil || target.Host == "" {
		writeBrokerError(w, http.StatusBadRequest, client.CodeBadRequest, "forward URL must be an absolute https URL")
		return
	}
	cred, err := s.Store.Redeem(ctx, r.Header.Get(client.HeaderLease), callerOf(ctx))
	if err != nil {
		if errors.Is(err, store.ErrLeaseInvalid) {
			writeBrokerError(w, http.StatusForbidden, client.CodeLeaseInvalid, "lease is unknown, expired or revoked")
			return
		}
		s.Log.Error("redeem lease failed", "error_kind", errorKind(err))
		writeBrokerError(w, http.StatusInternalServerError, client.CodeInternal, "broker could not open the credential")
		return
	}
	defer cred.Wipe()
	if !s.hostAllowed(cred.Provider, target.Host) {
		s.Log.Warn("forward refused", "lease_id", cred.LeaseID, "provider", cred.Provider, "host", target.Host)
		writeBrokerError(w, http.StatusForbidden, client.CodeHostRefused, "destination host is not allowed for this provider")
		return
	}

	out, err := http.NewRequestWithContext(ctx, r.Method, target.String(), http.MaxBytesReader(w, r.Body, maxForwardBody))
	if err != nil {
		writeBrokerError(w, http.StatusBadRequest, client.CodeBadRequest, "invalid forward request")
		return
	}
	out.ContentLength = r.ContentLength
	for k, vs := range r.Header {
		if strings.HasPrefix(http.CanonicalHeaderKey(k), "X-Yari-") {
			continue
		}
		for _, v := range vs {
			out.Header.Add(k, v)
		}
	}
	for _, h := range append(hopHeaders, requestDrop...) {
		out.Header.Del(h)
	}
	setCredential(out.Header, cred)

	resp, err := s.Upstream.Do(out)
	if err != nil {
		s.Log.Warn("forward failed", "lease_id", cred.LeaseID, "provider", cred.Provider, "host", target.Host, "error_kind", "upstream")
		writeBrokerError(w, http.StatusBadGateway, client.CodeUpstream, "provider request failed")
		return
	}
	defer func() { _ = resp.Body.Close() }()
	for k, vs := range resp.Header {
		if strings.HasPrefix(http.CanonicalHeaderKey(k), "X-Yari-") {
			continue
		}
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	for _, h := range append(hopHeaders, responseDrop...) {
		w.Header().Del(h)
	}
	w.WriteHeader(resp.StatusCode)
	red := newRedactor(w, cred.Token)
	_, copyErr := io.Copy(red, resp.Body)
	_ = red.Close()

	use := store.Use{Method: r.Method, Host: target.Host, Path: target.EscapedPath(), Status: resp.StatusCode}
	s.Log.Info("forwarded", "lease_id", cred.LeaseID, "provider", cred.Provider, "method", use.Method,
		"host", use.Host, "path", use.Path, "status", use.Status, "complete", copyErr == nil)
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.Store.RecordUse(auditCtx, cred, use); err != nil {
		s.Log.Error("audit of forwarded request failed", "lease_id", cred.LeaseID, "error_kind", errorKind(err))
	}
}

// setCredential adds the provider credential. Railway project tokens use their own header; every
// other supported method is a bearer token.
func setCredential(h http.Header, c *store.Credential) {
	if c.Provider == "railway" && c.AuthMethod == "project_token" {
		h.Set("Project-Access-Token", string(c.Token))
		return
	}
	h.Set("Authorization", "Bearer "+string(c.Token))
}

func (s *Server) storeError(w http.ResponseWriter, _ *http.Request, op string, err error) {
	switch {
	case errors.Is(err, store.ErrBadRequest):
		writeError(w, http.StatusBadRequest, client.CodeBadRequest, "invalid request")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, client.CodeNotFound, "not found")
	case errors.Is(err, store.ErrNoConnection):
		writeError(w, http.StatusUnprocessableEntity, client.CodeNoConnection, "no Connection for this provider in this workspace")
	case errors.Is(err, store.ErrPlanNotActive):
		writeError(w, http.StatusConflict, client.CodePlanNotActive, "plan is not applying")
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, client.CodeConflict, "a Connection for this provider already exists in this scope")
	default:
		s.Log.Error(op+" failed", "error_kind", errorKind(err))
		writeError(w, http.StatusInternalServerError, client.CodeInternal, "broker error")
	}
}

// errorKind names an internal error without its text, which could carry driver or KMS detail.
func errorKind(err error) string {
	switch {
	case errors.Is(err, keys.ErrDecrypt):
		return "decrypt"
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	}
	return "internal"
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, client.CodeBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, client.ErrorBody{Code: code, Message: msg})
}

// writeBrokerError marks a forward response as coming from the broker, not the provider.
func writeBrokerError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("X-Yari-Broker-Error", code)
	writeError(w, status, code, msg)
}
