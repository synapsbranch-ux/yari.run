package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/synapsbranch-ux/yari.run/internal/agent"
	"github.com/synapsbranch-ux/yari.run/internal/agent/harness"
	"github.com/synapsbranch-ux/yari.run/internal/audit"
	"github.com/synapsbranch-ux/yari.run/internal/config"
	"github.com/synapsbranch-ux/yari.run/internal/db"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
	"github.com/synapsbranch-ux/yari.run/internal/gateway"
	"github.com/synapsbranch-ux/yari.run/internal/sandbox"
	"github.com/synapsbranch-ux/yari.run/internal/termauth"
)

// ModelGateway is the part of the LiteLLM admin client the session job uses.
type ModelGateway interface {
	CreateSessionKey(ctx context.Context, sessionID, model string, budgetUSD float64, ttl time.Duration) (gateway.SessionKey, error)
	Spend(ctx context.Context, alias string) (float64, error)
	Revoke(ctx context.Context, alias string) error
}

// SessionWorker runs one Agent Session: it owns the sandbox, the model key and the step log, and
// starts the chosen harness in the sandbox terminal through agent.Runtime. It contains no agent
// loop: people work with the harness directly in its own terminal UI.
type SessionWorker struct {
	river.WorkerDefaults[RunAgentSessionArgs]

	Pool      *pgxpool.Pool
	Config    config.Config
	Sandboxes sandbox.Manager
	Gateway   ModelGateway
	Runtime   agent.Runtime
	Live      *LiveSessions // registry the command listener dispatches to
	Prompt    string        // yari.run operating rules for the harness
	// SpendPoll is how often the budget is checked. Defaults to 5s.
	SpendPoll time.Duration
}

// LiveSessions routes API commands (stop) to running sessions in this process.
type LiveSessions struct {
	mu sync.Mutex
	m  map[uuid.UUID]*liveSession
}

type liveSession struct {
	stop chan struct{}
	once sync.Once
}

// NewLiveSessions returns an empty registry.
func NewLiveSessions() *LiveSessions { return &LiveSessions{m: map[uuid.UUID]*liveSession{}} }

func (l *LiveSessions) add(id uuid.UUID) *liveSession {
	ls := &liveSession{stop: make(chan struct{})}
	l.mu.Lock()
	l.m[id] = ls
	l.mu.Unlock()
	return ls
}

func (l *LiveSessions) remove(id uuid.UUID) {
	l.mu.Lock()
	delete(l.m, id)
	l.mu.Unlock()
}

// Dispatch delivers a command to a session running here. Commands for other sessions are ignored.
func (l *LiveSessions) Dispatch(c Command) {
	l.mu.Lock()
	ls := l.m[c.SessionID]
	l.mu.Unlock()
	if ls == nil {
		return
	}
	if c.Type == CommandStop {
		ls.once.Do(func() { close(ls.stop) })
	}
}

// ListenForCommands listens on the NOTIFY channel until ctx ends and dispatches commands.
func ListenForCommands(ctx context.Context, pool *pgxpool.Pool, live *LiveSessions) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "LISTEN "+CommandChannel); err != nil {
		return err
	}
	for {
		n, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		var c Command
		if json.Unmarshal([]byte(n.Payload), &c) == nil {
			live.Dispatch(c)
		}
	}
}

// outcome is how a session ended.
type outcome struct {
	status string // succeeded, waiting_approval, failed, stopped
	reason string
}

// Work implements river.Worker.
func (w *SessionWorker) Work(ctx context.Context, job *river.Job[RunAgentSessionArgs]) error {
	org, sid := job.Args.OrganizationID, job.Args.SessionID
	mcpToken := job.Args.MCPToken

	var sess dbsqlc.AgentSession
	if err := db.WithTenant(ctx, w.Pool, org, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		sess, err = dbsqlc.New(tx).GetAgentSession(ctx, sid)
		return err
	}); err != nil {
		return fmt.Errorf("load session: %w", err)
	}
	if sess.Status != "queued" {
		slog.Info("session is not queued, skipping", "session", sid, "status", sess.Status)
		return nil
	}

	s := &running{w: w, org: org, sid: sid, sess: sess, mcpToken: mcpToken}
	// Cleanup always runs, including on panic. The deferred function never lets a failure to clean
	// up hide the original outcome.
	defer s.cleanup()
	s.result = outcome{status: "failed", reason: "internal error"}

	err := s.run(ctx)
	if err != nil {
		s.result = outcome{status: "failed", reason: err.Error()}
		slog.Error("agent session failed", "session", sid, "error", err)
	}
	return nil // the session row is the outcome; River must not retry a session
}

type running struct {
	w        *SessionWorker
	org, sid uuid.UUID
	sess     dbsqlc.AgentSession
	mcpToken string

	key    gateway.SessionKey
	sb     sandbox.Sandbox
	redact *agent.Redactor
	result outcome
}

func (s *running) tenant(ctx context.Context, fn func(ctx context.Context, q *dbsqlc.Queries) error) error {
	return db.WithTenant(ctx, s.w.Pool, s.org, func(ctx context.Context, tx pgx.Tx) error { return fn(ctx, dbsqlc.New(tx)) })
}

func (s *running) step(ctx context.Context, in audit.StepInput) error {
	in.Summary = s.redact.String(in.Summary)
	in.RawEvent = s.redact.Bytes(in.RawEvent)
	return s.tenant(ctx, func(ctx context.Context, q *dbsqlc.Queries) error {
		_, err := audit.AppendStep(ctx, q, s.org, s.sid, in)
		return err
	})
}

func (s *running) run(ctx context.Context) error {
	w := s.w
	// Register for commands before the status says running: the API sends a command only to a
	// running session, so none can arrive before this session is listening.
	live := w.Live.add(s.sid)
	defer w.Live.remove(s.sid)
	ttl := w.Config.AgentSessionTTL
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	budget := float64(s.sess.BudgetUsdMicros) / 1e6

	h, err := s.harness(ctx)
	if err != nil {
		return err
	}
	sandboxKey, err := termauth.SandboxKey(w.Config.TerminalSecret, s.sid)
	if err != nil {
		return err
	}

	// 1. Model key: one per session, one model, a budget, an expiry. Only its alias is stored.
	key, err := w.Gateway.CreateSessionKey(ctx, s.sid.String(), s.sess.Model, budget, ttl)
	if err != nil {
		return fmt.Errorf("create the session model key: %w", err)
	}
	s.key = key
	s.redact = agent.NewRedactor(sandboxKey, key.Key, s.mcpToken)

	if err := s.tenant(ctx, func(ctx context.Context, q *dbsqlc.Queries) error {
		if _, err := q.MarkAgentSessionRunning(ctx, dbsqlc.MarkAgentSessionRunningParams{ID: s.sid, GatewayKeyAlias: pgText(key.Alias)}); err != nil {
			return err
		}
		return audit.Record(ctx, q, audit.Event{OrganizationID: s.org, PrincipalID: s.sess.StartedBy, Action: "agent.session.started",
			ScopeType: "environment", ScopeID: s.sess.EnvironmentID, Target: s.sid.String(), AgentSessionID: s.sid,
			Metadata: map[string]any{"model": s.sess.Model, "harness": h.Name, "budget_usd": budget}})
	}); err != nil {
		return err
	}

	// 2. Sandbox, with the only secret it may hold as environment: the sandbox key.
	spec := sandbox.Spec{
		SessionID: s.sid.String(), Image: w.Config.AgentImage, TTL: ttl + 5*time.Minute,
		Network: sandbox.NetworkAgentEgress, Env: map[string]string{sandbox.SandboxKeyEnv: sandboxKey},
	}
	if !h.BuiltIn {
		spec.Image = h.Image
		spec.Entrypoint = sandbox.InjectedTermEntrypoint()
	}
	sb, err := w.Sandboxes.Create(ctx, spec)
	if err != nil {
		return fmt.Errorf("create the sandbox: %w", err)
	}
	s.sb = sb
	if !h.BuiltIn {
		if err := s.injectTerm(ctx, sb); err != nil {
			return err
		}
	}
	if err := s.tenant(ctx, func(ctx context.Context, q *dbsqlc.Queries) error {
		return q.SetAgentSessionSandbox(ctx, dbsqlc.SetAgentSessionSandboxParams{ID: s.sid, SandboxID: pgText(sb.ID()), SandboxEndpoint: pgText(sb.Endpoint())})
	}); err != nil {
		return err
	}

	// 3. Start the harness in the sandbox terminal.
	runCtx, cancel := context.WithTimeout(ctx, ttl)
	defer cancel()
	r, err := w.Runtime.Start(runCtx, agent.SessionSpec{
		SessionID: s.sid.String(), EnvironmentID: s.sess.EnvironmentID.String(), Goal: s.sess.Goal, Rules: w.Prompt, Model: s.sess.Model,
		LLMBaseURL: w.Config.LLMBaseURL, LLMKey: key.Key, MCPURL: w.Config.MCPURL, MCPToken: s.mcpToken,
		SandboxKey: sandboxKey, Harness: h,
	}, sb)
	if err != nil {
		return fmt.Errorf("start %s: %w", h.Name, err)
	}

	// 4. Wait for the harness to end, a stop, the budget or the time limit. The worker is the only
	// writer of lifecycle steps; plan steps come from the API.
	poll := w.SpendPoll
	if poll <= 0 {
		poll = 5 * time.Second
	}
	spendTick := time.NewTicker(poll)
	defer spendTick.Stop()
	var stopped, budgetGone, stopping bool
	stopRun := func() {
		if !stopping {
			stopping = true
			_ = r.Stop(context.WithoutCancel(ctx))
		}
	}
	events := r.Events()
loop:
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				break loop
			}
			if err := s.step(ctx, s.classify(ev)); err != nil {
				slog.Error("append step", "session", s.sid, "error", err)
			}
			if ev.Kind == agent.EventError && gateway.IsBudgetExhausted(ev.Summary) && !budgetGone {
				budgetGone = true
				stopRun()
			}
		case <-live.stop:
			stopped = true
			stopRun()
		case <-spendTick.C:
			spend, err := w.Gateway.Spend(ctx, key.Alias)
			if err == nil && spend >= budget && budget > 0 && !budgetGone {
				budgetGone = true
				stopRun()
			}
		case <-runCtx.Done():
			stopRun()
			events = nil // stop reading; wait for Done
			break loop
		}
	}
	runErr := <-r.Done()

	switch {
	case budgetGone:
		_ = s.step(ctx, audit.StepInput{Kind: "guardrail", Location: "none", Summary: "budget exhausted: the model gateway refuses further calls", RawEvent: []byte(`{"guardrail":"budget"}`)})
		s.result = outcome{"failed", "budget exhausted"}
	case stopped:
		s.result = outcome{"stopped", "stopped by a person"}
	case errors.Is(runCtx.Err(), context.DeadlineExceeded):
		_ = s.step(ctx, audit.StepInput{Kind: "guardrail", Location: "none", Summary: "session time limit reached", RawEvent: []byte(`{"guardrail":"ttl"}`)})
		s.result = outcome{"failed", "time limit reached"}
	case runErr != nil:
		_ = s.step(ctx, audit.StepInput{Kind: "error", Location: "none", Summary: runErr.Error(), RawEvent: mustJSON(map[string]any{"error": runErr.Error()})})
		s.result = outcome{"failed", runErr.Error()}
	default:
		s.result = outcome{"succeeded", ""}
		if s.pendingPlan(ctx) {
			s.result = outcome{"waiting_approval", "a plan is waiting for approval"}
		}
	}
	return nil
}

// harness resolves the session's harness: a built-in one, or the organization harness it names.
func (s *running) harness(ctx context.Context) (harness.Harness, error) {
	if s.sess.Runtime != harness.Custom {
		h, ok := harness.BuiltIn(s.sess.Runtime)
		if !ok {
			return harness.Harness{}, fmt.Errorf("unknown harness %q", s.sess.Runtime)
		}
		return h, nil
	}
	if !s.sess.HarnessID.Valid {
		return harness.Harness{}, fmt.Errorf("the harness %q was removed", s.sess.HarnessName)
	}
	var row dbsqlc.Harness
	if err := s.tenant(ctx, func(ctx context.Context, q *dbsqlc.Queries) error {
		var err error
		row, err = q.GetHarness(ctx, s.sess.HarnessID.UUID)
		return err
	}); err != nil {
		return harness.Harness{}, fmt.Errorf("load the harness %q: %w", s.sess.HarnessName, err)
	}
	return harness.Harness{ID: row.ID.String(), Name: row.Name, Image: row.Image, Command: row.Command, Protocol: harness.Protocol(row.Protocol)}, nil
}

// injectTerm copies yari-term into a sandbox that runs an organization harness image. The
// container's entrypoint waits for it and then runs it.
func (s *running) injectTerm(ctx context.Context, sb sandbox.Sandbox) error {
	bin, err := os.ReadFile(s.w.Config.TermBinary)
	if err != nil {
		return fmt.Errorf("read the yari-term binary (build it with make service-binaries): %w", err)
	}
	part := sandbox.InjectedTermPath + ".part"
	if err := sb.WriteFile(ctx, part, bin); err != nil {
		return fmt.Errorf("copy yari-term into the sandbox: %w", err)
	}
	res, err := sb.Exec(ctx, []string{"sh", "-c", `chmod 0755 "$1" && mv "$1" "$2"`, "sh", part, sandbox.InjectedTermPath}, sandbox.ExecOptions{Dir: "/", Timeout: 30 * time.Second})
	if err != nil || res.ExitCode != 0 {
		return fmt.Errorf("install yari-term in the sandbox: %v %s", err, strings.TrimSpace(res.Stderr))
	}
	return nil
}

// pendingPlan reports whether the session's last plan is waiting for approval.
func (s *running) pendingPlan(ctx context.Context) bool {
	pending := false
	_ = s.tenant(ctx, func(ctx context.Context, q *dbsqlc.Queries) error {
		n, err := q.CountSessionPlansPendingApproval(ctx, uuid.NullUUID{UUID: s.sid, Valid: true})
		pending = err == nil && n > 0
		return nil
	})
	return pending
}

// classify maps a runtime event to a step.
func (s *running) classify(ev agent.Event) audit.StepInput {
	loc := ev.Location
	if loc == "" {
		loc = agent.LocationNone
	}
	return audit.StepInput{Kind: string(ev.Kind), Tool: ev.Tool, Location: loc, Summary: ev.Summary, RawEvent: ev.Raw, ExternalEventID: ev.ExternalID}
}

// cleanup always destroys the sandbox, revokes the model key and the session token, records the
// final spend and status, and writes the ended audit event. Each step is tried even if another fails.
func (s *running) cleanup() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	w := s.w

	if s.sb != nil {
		if err := s.sb.Destroy(ctx); err != nil {
			slog.Error("destroy sandbox", "session", s.sid, "error", err)
		}
	}
	var spendMicros int64
	if s.key.Alias != "" {
		if spend, err := w.Gateway.Spend(ctx, s.key.Alias); err == nil {
			spendMicros = int64(spend * 1e6)
		}
		if err := w.Gateway.Revoke(ctx, s.key.Alias); err != nil {
			slog.Error("revoke model key", "session", s.sid, "error", err)
		}
	}
	err := s.tenant(ctx, func(ctx context.Context, q *dbsqlc.Queries) error {
		if _, err := q.RevokeAPITokensByLabel(ctx, sessionTokenLabel(s.sid)); err != nil {
			return err
		}
		if _, err := q.FinishAgentSession(ctx, dbsqlc.FinishAgentSessionParams{ID: s.sid, Status: s.result.status, SpendUsdMicros: spendMicros}); err != nil {
			return err
		}
		return audit.Record(ctx, q, audit.Event{OrganizationID: s.org, PrincipalID: s.sess.AgentPrincipalID, Action: "agent.session.ended",
			ScopeType: "environment", ScopeID: s.sess.EnvironmentID, Target: s.sid.String(), AgentSessionID: s.sid,
			Metadata: map[string]any{"status": s.result.status, "reason": s.result.reason, "spend_usd_micros": spendMicros}})
	})
	if err != nil {
		slog.Error("record session end", "session", s.sid, "error", err)
	}
}

// sessionTokenLabel must match api.SessionTokenLabel. It is duplicated to keep jobs free of an api import.
func sessionTokenLabel(session uuid.UUID) string { return "agent-session:" + session.String() }

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
