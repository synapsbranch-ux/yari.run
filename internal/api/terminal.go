package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"

	"connectrpc.com/connect"
	"github.com/coder/websocket"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/internal/audit"
	"github.com/synapsbranch-ux/yari.run/internal/authz"
	"github.com/synapsbranch-ux/yari.run/internal/db"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
	"github.com/synapsbranch-ux/yari.run/internal/termauth"
)

// TerminalPath is where the API relays session terminals.
const TerminalPath = "/v1/terminal"

// usedTickets remembers redeemed ticket nonces until they expire, so a ticket opens one terminal
// on this API instance.
type usedTickets struct {
	mu sync.Mutex
	m  map[string]time.Time
}

func (u *usedTickets) redeem(nonce string, expires time.Time) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	now := time.Now()
	for n, exp := range u.m {
		if now.After(exp) {
			delete(u.m, n)
		}
	}
	if _, seen := u.m[nonce]; seen {
		return false
	}
	u.m[nonce] = expires
	return true
}

// OpenTerminal returns a short-lived path to the session terminal. Only the person who started
// the session may open it, with agent.run on the environment, while it runs.
func (s *Server) OpenTerminal(ctx context.Context, req *connect.Request[yariv1.OpenTerminalRequest]) (*connect.Response[yariv1.OpenTerminalResponse], error) {
	id, err := parseID("session_id", req.Msg.SessionId)
	if err != nil {
		return nil, err
	}
	if err := termauth.CheckSecret(s.Config.TerminalSecret); err != nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("session terminals are not configured on this server: %w", err))
	}
	var ticket termauth.Ticket
	err = s.findOrg(ctx, "session", func(ctx context.Context, t *tx) error {
		sess, err := s.loadSession(ctx, t, id)
		if err != nil {
			return err
		}
		scope := envScope(sess.EnvironmentID)
		if _, err := t.check(ctx, authz.AgentRun, scope); err != nil {
			return err
		}
		if sess.StartedBy != t.P.ID {
			return connect.NewError(connect.CodePermissionDenied, errors.New("only the person who started this session can use its terminal"))
		}
		if sess.Status != "running" || !sess.SandboxEndpoint.Valid {
			return connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("the session is %s; its terminal opens once the sandbox is running", sess.Status))
		}
		nonce := make([]byte, 16)
		if _, err := rand.Read(nonce); err != nil {
			return err
		}
		ticket = termauth.Ticket{Organization: t.Org, Session: id, Principal: t.P.ID, Expires: time.Now().Add(termauth.TicketTTL).Unix(), Nonce: hex.EncodeToString(nonce)}
		return t.audit(ctx, "agent.session.terminal.open", scope, id.String(), nil, uuid.Nil, id)
	})
	if err != nil {
		return nil, err
	}
	signed, err := termauth.Sign(s.Config.TerminalSecret, ticket)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&yariv1.OpenTerminalResponse{
		Path:      TerminalPath + "?ticket=" + url.QueryEscape(signed),
		ExpiresAt: timestamppb.New(time.Unix(ticket.Expires, 0)),
	}), nil
}

// originPatterns turns the CORS origins into the host patterns the websocket accepts.
func (s *Server) originPatterns() []string {
	var out []string
	for _, o := range s.Config.CORSOrigins {
		if u, err := url.Parse(o); err == nil && u.Host != "" {
			out = append(out, u.Host)
		}
	}
	return out
}

// serveTerminal relays a person's websocket to the terminal server in the session sandbox. The
// browser never sees the sandbox key; the API adds it on the inner connection.
func (s *Server) serveTerminal(w http.ResponseWriter, r *http.Request) {
	t, err := termauth.Verify(s.Config.TerminalSecret, r.URL.Query().Get("ticket"), time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if !s.tickets.redeem(t.Nonce, time.Unix(t.Expires, 0).Add(time.Minute)) {
		http.Error(w, "this terminal ticket was already used", http.StatusUnauthorized)
		return
	}
	var sess dbsqlc.AgentSession
	err = db.WithTenant(r.Context(), s.Pool, t.Organization, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		sess, err = dbsqlc.New(tx).GetAgentSession(ctx, t.Session)
		return err
	})
	switch {
	case err != nil:
		http.Error(w, "session not found", http.StatusNotFound)
		return
	case sess.StartedBy != t.Principal:
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	case sess.Status != "running" || !sess.SandboxEndpoint.Valid:
		http.Error(w, "the session is not running", http.StatusConflict)
		return
	}
	key, err := termauth.SandboxKey(s.Config.TerminalSecret, sess.ID)
	if err != nil {
		http.Error(w, "terminal unavailable", http.StatusServiceUnavailable)
		return
	}

	inner, resp, err := dialSandbox(r.Context(), "ws"+strings.TrimPrefix(sess.SandboxEndpoint.String, "http")+"/attach", key)
	if err != nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		slog.Warn("reach the sandbox terminal", "session", sess.ID, "status", status, "error", err)
		http.Error(w, "the sandbox terminal is not reachable", http.StatusBadGateway)
		return
	}
	defer inner.CloseNow()
	inner.SetReadLimit(4 << 20)

	outer, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: s.originPatterns()})
	if err != nil {
		return
	}
	defer outer.CloseNow()
	outer.SetReadLimit(1 << 20)
	_ = s.recordTerminal(r.Context(), sess, t, "agent.session.terminal.attach")

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go relay(ctx, cancel, outer, inner) // keystrokes and resizes
	relay(ctx, cancel, inner, outer)    // terminal output and exit
	_ = outer.Close(websocket.StatusNormalClosure, "")
}

// relay copies messages from src to dst, keeping their type, until either side ends.
func relay(ctx context.Context, cancel context.CancelFunc, src, dst *websocket.Conn) {
	defer cancel()
	for {
		typ, data, err := src.Read(ctx)
		if err != nil {
			if cs := websocket.CloseStatus(err); cs != -1 {
				_ = dst.Close(cs, "")
			}
			return
		}
		if err := dst.Write(ctx, typ, data); err != nil {
			return
		}
	}
}

func (s *Server) recordTerminal(ctx context.Context, sess dbsqlc.AgentSession, t termauth.Ticket, action string) error {
	return db.WithTenant(ctx, s.Pool, t.Organization, func(ctx context.Context, tx pgx.Tx) error {
		return audit.Record(ctx, dbsqlc.New(tx), audit.Event{OrganizationID: t.Organization, PrincipalID: t.Principal, Action: action,
			ScopeType: string(authz.ScopeEnvironment), ScopeID: sess.EnvironmentID, Target: sess.ID.String(), AgentSessionID: sess.ID})
	})
}

// dialSandbox attaches to the sandbox terminal. The sandbox is recorded as soon as its container
// exists, a moment before its terminal server listens, so a refused connection is retried for a
// short while; any answer from the terminal server is final.
func dialSandbox(ctx context.Context, target, key string) (*websocket.Conn, *http.Response, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	opts := &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer " + key}}}
	for {
		c, resp, err := websocket.Dial(ctx, target, opts)
		if err == nil || resp != nil || !errors.Is(err, syscall.ECONNREFUSED) {
			return c, resp, err
		}
		select {
		case <-ctx.Done():
			return nil, nil, err
		case <-time.After(250 * time.Millisecond):
		}
	}
}
