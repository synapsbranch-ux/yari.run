package jobs_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/coder/websocket"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"

	"github.com/synapsbranch-ux/yari.run/agent/prompts"
	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/internal/agent/terminal"
	"github.com/synapsbranch-ux/yari.run/internal/config"
	"github.com/synapsbranch-ux/yari.run/internal/jobs"
	sandboxdocker "github.com/synapsbranch-ux/yari.run/internal/sandbox/docker"
	"github.com/synapsbranch-ux/yari.run/internal/term"
)

// Integration tests with real hardened containers, the real terminal runtime and the API relay.
// Need YARI_TEST_DOCKER=1, the yari-agent-net network and the agent image (make agent-image).
// YARI_TEST_BASE_IMAGE is the base of the organization harness image (default alpine:3.22).

func dockerWorker(t *testing.T, h *sessionHarness) *jobs.SessionWorker {
	t.Helper()
	if os.Getenv("YARI_TEST_DOCKER") != "1" {
		t.Skip("YARI_TEST_DOCKER=1 is not set")
	}
	image := os.Getenv("YARI_AGENT_IMAGE")
	if image == "" {
		image = "yari-agent:dev"
	}
	m, err := sandboxdocker.New(context.Background(), sandboxdocker.Config{Runtime: os.Getenv("YARI_SANDBOX_RUNTIME")})
	require.NoError(t, err)
	return &jobs.SessionWorker{
		Pool: h.pool, Sandboxes: m, Gateway: h.gw, Runtime: &terminal.Runtime{}, Live: h.live, Prompt: prompts.System,
		Config: config.Config{Env: "dev", AgentImage: image, AgentSessionTTL: 5 * time.Minute, TerminalSecret: terminalSecret,
			MCPURL: "http://yari-mcp:8090/mcp", LLMBaseURL: "http://litellm:4000"},
	}
}

// attach opens the session terminal through the API as the person who started it.
func (h *sessionHarness) attach(t *testing.T, session string) *websocket.Conn {
	t.Helper()
	ctx := context.Background()
	var path string
	require.Eventually(t, func() bool {
		open, err := h.owner.OpenTerminal(ctx, connect.NewRequest(&yariv1.OpenTerminalRequest{SessionId: session}))
		if err != nil {
			return false
		}
		path = open.Msg.Path
		return true
	}, 90*time.Second, 200*time.Millisecond, "the terminal opens once the sandbox runs")
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(h.apiURL, "http")+path, nil)
	require.NoError(t, err)
	c.SetReadLimit(8 << 20)
	resize, _ := json.Marshal(term.Control{Type: "resize", Cols: 120, Rows: 36})
	require.NoError(t, c.Write(ctx, websocket.MessageText, resize))
	return c
}

func readTerminal(t *testing.T, c *websocket.Conn, want string, timeout time.Duration) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var out strings.Builder
	for !strings.Contains(out.String(), want) {
		typ, data, err := c.Read(ctx)
		require.NoError(t, err, "waiting for %q in the terminal", want)
		if typ == websocket.MessageBinary {
			out.Write(data)
		}
	}
	return out.String()
}

func sessionContainers(t *testing.T, w *jobs.SessionWorker, session string) int {
	t.Helper()
	list, err := w.Sandboxes.(*sandboxdocker.Manager).Client().ContainerList(context.Background(),
		client.ContainerListOptions{All: true, Filters: make(client.Filters).Add("label", "yari.session="+session)})
	require.NoError(t, err)
	return len(list.Items)
}

// OpenCode, the default harness, starts in a real hardened sandbox wired to the session's gateway
// provider, and a person sees its terminal UI through the API. Stop ends it.
func TestOpenCodeTerminalInARealSandbox(t *testing.T) {
	h := newSessionHarness(t)
	w := dockerWorker(t, h)
	lctx, lcancel := context.WithCancel(context.Background())
	defer lcancel()
	go func() { _ = jobs.ListenForCommands(lctx, h.pool, h.live) }() // delivers StopSession, as in the worker
	args, _ := h.start(h.org.DevEnvID, "")
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.work(w, args)
	}()

	c := h.attach(t, args.SessionID.String())
	defer c.CloseNow()
	readTerminal(t, c, "yari gateway", 60*time.Second) // OpenCode's footer names the provider yari configured

	_, err := h.owner.StopSession(context.Background(), connect.NewRequest(&yariv1.StopSessionRequest{SessionId: args.SessionID.String()}))
	require.NoError(t, err)
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("the session did not stop")
	}
	s := h.session(args.SessionID)
	require.Equal(t, "stopped", s.Status)
	require.Zero(t, sessionContainers(t, w, args.SessionID.String()), "the sandbox container is gone")
	require.True(t, h.gw.wasRevoked(s.GatewayKeyAlias.String))
}

// An organization harness runs from its own image: yari-term is copied in, the harness gets the
// session secrets in its protocol's variables, and the session ends when the harness exits.
func TestOrganizationHarnessInARealSandbox(t *testing.T) {
	h := newSessionHarness(t)
	w := dockerWorker(t, h)

	base := os.Getenv("YARI_TEST_BASE_IMAGE")
	if base == "" {
		base = "alpine:3.22"
	}
	image := "yari-harness-test:dev"
	build := exec.Command("docker", "build", "-q", "-t", image, "-")
	build.Stdin = strings.NewReader("FROM " + base + "\nUSER 10001:10001\n")
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))

	bin := filepath.Join(t.TempDir(), "yari-term")
	gobuild := exec.Command("go", "build", "-o", bin, "github.com/synapsbranch-ux/yari.run/cmd/yari-term")
	gobuild.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux")
	out, err = gobuild.CombinedOutput()
	require.NoError(t, err, string(out))
	w.Config.TermBinary = bin

	created, err := h.owner.CreateHarness(context.Background(), connect.NewRequest(&yariv1.CreateHarnessRequest{
		OrganizationId: h.org.ID.String(), Name: "Plain shell", Image: image, Command: []string{"/bin/sh"},
		Protocol: yariv1.HarnessProtocol_HARNESS_PROTOCOL_ANTHROPIC,
	}))
	require.NoError(t, err)
	args, _ := h.startWith(&yariv1.StartSessionRequest{EnvironmentId: h.org.DevEnvID.String(), Harness: created.Msg.Harness.Id})
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.work(w, args)
	}()

	c := h.attach(t, args.SessionID.String())
	defer c.CloseNow()
	ctx := context.Background()
	require.NoError(t, c.Write(ctx, websocket.MessageBinary, []byte(
		`echo "base=$ANTHROPIC_BASE_URL home=$HOME"; test -n "$ANTHROPIC_AUTH_TOKEN" && test -n "$YARI_MCP_TOKEN" && echo secrets-present; env | grep -c YARI_SANDBOX_KEY; cat "$YARI_RULES_FILE" | head -c 40; echo; id -u`+"\r")))
	got := readTerminal(t, c, "10001", 30*time.Second)
	require.Contains(t, got, "base=http://litellm:4000 home=/workspace/home")
	require.Contains(t, got, "secrets-present")
	require.Contains(t, got, "\r\n0\r\n", "the sandbox key is not in the harness environment")
	require.Contains(t, got, "You are working in a yari.run")
	require.NoError(t, c.Write(ctx, websocket.MessageBinary, []byte("exit\r")))

	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("the session did not end")
	}
	require.Equal(t, "succeeded", h.session(args.SessionID).Status)
	require.Zero(t, sessionContainers(t, w, args.SessionID.String()))
}
