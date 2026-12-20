package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/coder/websocket"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/internal/db"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbtest"
	"github.com/synapsbranch-ux/yari.run/internal/term"
	"github.com/synapsbranch-ux/yari.run/internal/termauth"
)

func TestHarnessesBuiltInAndOrganization(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	o := dbtest.SeedOrg(t, h.pool)
	owner := h.as(asUser(o.Subject))
	dev := h.as(asUser(dbtest.AddMember(t, h.pool, o, "developer", "organization", o.ID).Subject))

	list, err := dev.Agent.ListHarnesses(ctx, connect.NewRequest(&yariv1.ListHarnessesRequest{OrganizationId: o.ID.String()}))
	require.NoError(t, err)
	require.Equal(t, "opencode", list.Msg.DefaultHarness)
	var ids []string
	for _, x := range list.Msg.Harnesses {
		require.True(t, x.BuiltIn)
		require.Equal(t, x.Id != "crush" && x.Id != "kimi-code", x.AcceptsPrompt, x.Id)
		ids = append(ids, x.Id)
	}
	require.Equal(t, []string{"opencode", "claude-code", "codex", "gemini-cli", "grok", "copilot", "qwen-code", "codebuddy", "kilo", "mistral-vibe", "openhands", "kimi-code", "crush"}, ids)

	aider := &yariv1.CreateHarnessRequest{OrganizationId: o.ID.String(), Name: "Aider", Image: "registry.example.com/tools/aider:0.86",
		Command: []string{"aider", "--no-auto-commits"}, Protocol: yariv1.HarnessProtocol_HARNESS_PROTOCOL_OPENAI}
	_, err = dev.Agent.CreateHarness(ctx, connect.NewRequest(aider))
	require.Equal(t, connect.CodePermissionDenied, code(err), "developers cannot add harnesses")

	for name, bad := range map[string]func(r *yariv1.CreateHarnessRequest){
		"no name":        func(r *yariv1.CreateHarnessRequest) { r.Name = " " },
		"built-in name":  func(r *yariv1.CreateHarnessRequest) { r.Name = "claude code" },
		"bad image":      func(r *yariv1.CreateHarnessRequest) { r.Image = "Not An Image!" },
		"no command":     func(r *yariv1.CreateHarnessRequest) { r.Command = nil },
		"empty program":  func(r *yariv1.CreateHarnessRequest) { r.Command = []string{""} },
		"no protocol":    func(r *yariv1.CreateHarnessRequest) { r.Protocol = yariv1.HarnessProtocol_HARNESS_PROTOCOL_UNSPECIFIED },
		"too many args":  func(r *yariv1.CreateHarnessRequest) { r.Command = make([]string, 40); r.Command[0] = "x" },
		"nul in command": func(r *yariv1.CreateHarnessRequest) { r.Command = []string{"a\x00b"} },
	} {
		req := proto.Clone(aider).(*yariv1.CreateHarnessRequest)
		bad(req)
		_, err := owner.Agent.CreateHarness(ctx, connect.NewRequest(req))
		require.Equal(t, connect.CodeInvalidArgument, code(err), name)
	}

	created, err := owner.Agent.CreateHarness(ctx, connect.NewRequest(aider))
	require.NoError(t, err)
	hid := created.Msg.Harness.Id
	require.False(t, created.Msg.Harness.BuiltIn)
	_, err = owner.Agent.CreateHarness(ctx, connect.NewRequest(aider))
	require.Equal(t, connect.CodeAlreadyExists, code(err), "names are unique per organization")

	list, err = dev.Agent.ListHarnesses(ctx, connect.NewRequest(&yariv1.ListHarnessesRequest{OrganizationId: o.ID.String()}))
	require.NoError(t, err)
	require.Len(t, list.Msg.Harnesses, len(ids)+1)
	added := list.Msg.Harnesses[len(ids)]
	require.Equal(t, "Aider", added.Name)
	require.Equal(t, []string{"aider", "--no-auto-commits"}, added.Command)

	// Another organization cannot see or use it.
	other := dbtest.SeedOrg(t, h.pool)
	oc := h.as(asUser(other.Subject))
	_, err = oc.Agent.StartSession(ctx, connect.NewRequest(&yariv1.StartSessionRequest{EnvironmentId: other.DevEnvID.String(), Harness: hid}))
	require.Equal(t, connect.CodeNotFound, code(err))
	_, err = oc.Agent.DeleteHarness(ctx, connect.NewRequest(&yariv1.DeleteHarnessRequest{HarnessId: hid}))
	require.Equal(t, connect.CodeNotFound, code(err))

	// Sessions pick a harness; the goal is optional.
	s1, err := dev.Agent.StartSession(ctx, connect.NewRequest(&yariv1.StartSessionRequest{EnvironmentId: o.DevEnvID.String(), Harness: hid}))
	require.NoError(t, err)
	require.Equal(t, "custom", s1.Msg.Session.Runtime)
	require.Equal(t, hid, s1.Msg.Session.Harness)
	require.Equal(t, "Aider", s1.Msg.Session.HarnessName)
	s2, err := dev.Agent.StartSession(ctx, connect.NewRequest(&yariv1.StartSessionRequest{EnvironmentId: o.DevEnvID.String(), Harness: "codex", Goal: "fix the build"}))
	require.NoError(t, err)
	require.Equal(t, "codex", s2.Msg.Session.Harness)
	require.Equal(t, "Codex", s2.Msg.Session.HarnessName)
	_, err = dev.Agent.StartSession(ctx, connect.NewRequest(&yariv1.StartSessionRequest{EnvironmentId: o.DevEnvID.String(), Harness: "vim"}))
	require.Equal(t, connect.CodeInvalidArgument, code(err))
	// Crush has no way to take a first instruction, so one is refused instead of silently dropped.
	_, err = dev.Agent.StartSession(ctx, connect.NewRequest(&yariv1.StartSessionRequest{EnvironmentId: o.DevEnvID.String(), Harness: "crush", Goal: "fix the build"}))
	require.Equal(t, connect.CodeInvalidArgument, code(err))
	s3, err := dev.Agent.StartSession(ctx, connect.NewRequest(&yariv1.StartSessionRequest{EnvironmentId: o.DevEnvID.String(), Harness: "crush"}))
	require.NoError(t, err)
	require.Equal(t, "Crush", s3.Msg.Session.HarnessName)

	// Deleting the harness keeps the session's record of it.
	_, err = owner.Agent.DeleteHarness(ctx, connect.NewRequest(&yariv1.DeleteHarnessRequest{HarnessId: hid}))
	require.NoError(t, err)
	got, err := dev.Agent.GetSession(ctx, connect.NewRequest(&yariv1.GetSessionRequest{SessionId: s1.Msg.Session.Id}))
	require.NoError(t, err)
	require.Equal(t, "Aider", got.Msg.Session.HarnessName)
	require.Empty(t, got.Msg.Session.Harness)
}

// The API relays a person's websocket to the terminal server of the session sandbox, here a real
// yari-term server in process with a real PTY.
func TestOpenTerminalRelaysToTheSandboxTerminal(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	o := dbtest.SeedOrg(t, h.pool)
	owner := h.as(asUser(o.Subject))
	dev := h.as(asUser(dbtest.AddMember(t, h.pool, o, "developer", "organization", o.ID).Subject))

	resp, err := owner.Agent.StartSession(ctx, connect.NewRequest(&yariv1.StartSessionRequest{EnvironmentId: o.DevEnvID.String()}))
	require.NoError(t, err)
	sid := uuid.MustParse(resp.Msg.Session.Id)

	_, err = owner.Agent.OpenTerminal(ctx, connect.NewRequest(&yariv1.OpenTerminalRequest{SessionId: sid.String()}))
	require.Equal(t, connect.CodeFailedPrecondition, code(err), "no terminal before the sandbox runs")

	// Play the worker: a terminal server with the session's sandbox key, and the session running.
	key, err := termauth.SandboxKey(testTerminalSecret, sid)
	require.NoError(t, err)
	srv, err := term.New(key, []string{"PATH=/usr/bin:/bin"})
	require.NoError(t, err)
	sandboxHTTP := httptest.NewServer(srv.Handler())
	t.Cleanup(sandboxHTTP.Close)
	t.Cleanup(func() { srv.Stop(time.Second) })
	require.NoError(t, srv.Start(term.StartRequest{Argv: []string{"/bin/sh"}, Env: map[string]string{"PS1": "$ "}}))
	require.NoError(t, db.WithTenant(ctx, h.pool, o.ID, func(ctx context.Context, tx pgx.Tx) error {
		q := dbsqlc.New(tx)
		if _, err := q.MarkAgentSessionRunning(ctx, dbsqlc.MarkAgentSessionRunningParams{ID: sid, GatewayKeyAlias: pgText("alias")}); err != nil {
			return err
		}
		return q.SetAgentSessionSandbox(ctx, dbsqlc.SetAgentSessionSandboxParams{ID: sid, SandboxID: pgText("c1"), SandboxEndpoint: pgText(sandboxHTTP.URL)})
	}))

	_, err = dev.Agent.OpenTerminal(ctx, connect.NewRequest(&yariv1.OpenTerminalRequest{SessionId: sid.String()}))
	require.Equal(t, connect.CodePermissionDenied, code(err), "only the person who started the session")

	open, err := owner.Agent.OpenTerminal(ctx, connect.NewRequest(&yariv1.OpenTerminalRequest{SessionId: sid.String()}))
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(open.Msg.Path, "/v1/terminal?ticket="))
	require.NotContains(t, open.Msg.Path, key, "the sandbox key never leaves the server side")
	wsURL := "ws" + strings.TrimPrefix(h.url, "http") + open.Msg.Path

	c, _, err := websocket.Dial(ctx, wsURL, nil)
	require.NoError(t, err)
	defer c.CloseNow()
	resize, _ := json.Marshal(term.Control{Type: "resize", Cols: 90, Rows: 20})
	require.NoError(t, c.Write(ctx, websocket.MessageText, resize))
	require.NoError(t, c.Write(ctx, websocket.MessageBinary, []byte("stty size; echo relay-$((6*7))\r")))
	rctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var out strings.Builder
	for !strings.Contains(out.String(), "relay-42") || !strings.Contains(out.String(), "20 90") {
		_, data, err := c.Read(rctx)
		require.NoError(t, err, out.String())
		out.Write(data)
	}

	// A ticket opens one terminal, and forged or missing tickets open none.
	for _, path := range []string{open.Msg.Path, "/v1/terminal?ticket=forged", "/v1/terminal"} {
		_, r, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(h.url, "http")+path, nil)
		require.Error(t, err, path)
		require.Equal(t, http.StatusUnauthorized, r.StatusCode, path)
	}

	var actions []string
	require.NoError(t, db.WithTenant(ctx, h.pool, o.ID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := dbsqlc.New(tx).ListAuditEvents(ctx, dbsqlc.ListAuditEventsParams{PageSize: 100})
		for _, r := range rows {
			actions = append(actions, r.Action)
		}
		return err
	}))
	require.Contains(t, actions, "agent.session.terminal.open")
	require.Contains(t, actions, "agent.session.terminal.attach")
}
