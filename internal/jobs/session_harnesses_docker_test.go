package jobs_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/coder/websocket"
	"github.com/stretchr/testify/require"

	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/internal/agent/harness"
	"github.com/synapsbranch-ux/yari.run/internal/jobs"
	"github.com/synapsbranch-ux/yari.run/internal/mcpserver"
)

// recorder stands where the model gateway and the yari MCP server are, on the sandbox network, and
// notes which credentials each request carried. The test is about where a harness sends its
// requests and with what, not about a conversation: model requests get an error, and the tools
// endpoint answers as an MCP server with no tools, because some harnesses stop when theirs fail.
type recorder struct {
	mu   sync.Mutex
	llm  []string // credentials seen on model requests
	mcp  []string // "<authorization> <session header>" seen on /mcp
	base string
}

func newRecorder(t *testing.T) *recorder {
	t.Helper()
	out, err := exec.Command("docker", "network", "inspect", "yari-agent-net", "--format", "{{(index .IPAM.Config 0).Gateway}}").CombinedOutput()
	require.NoError(t, err, string(out))
	host := strings.TrimSpace(string(out))
	ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	require.NoError(t, err)
	r := &recorder{base: "http://" + ln.Addr().String()}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		isMCP := strings.HasPrefix(req.URL.Path, "/mcp")
		r.mu.Lock()
		if isMCP && req.Method == http.MethodPost {
			r.mcp = append(r.mcp, req.Header.Get("Authorization")+" "+req.Header.Get(mcpserver.SessionHeader))
		} else if !isMCP && req.Method == http.MethodPost {
			r.llm = append(r.llm, strings.Join([]string{req.Header.Get("Authorization"), req.Header.Get("X-Api-Key"), req.Header.Get("X-Goog-Api-Key"), req.URL.Query().Get("key")}, " "))
		}
		r.mu.Unlock()
		if isMCP {
			answerMCP(w, req)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"test recorder","type":"server_error"}}`))
	}))
	srv.Listener.Close()
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return r
}

// answerMCP is the least an MCP server over HTTP says: it accepts the handshake and lists no tools.
func answerMCP(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var msg struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
		Params struct {
			ProtocolVersion string `json:"protocolVersion"`
		} `json:"params"`
	}
	_ = json.NewDecoder(req.Body).Decode(&msg)
	if len(msg.ID) == 0 { // a notification
		w.WriteHeader(http.StatusAccepted)
		return
	}
	result := map[string]any{}
	switch msg.Method {
	case "initialize":
		version := msg.Params.ProtocolVersion
		if version == "" {
			version = "2025-03-26"
		}
		result = map[string]any{"protocolVersion": version, "capabilities": map[string]any{"tools": map[string]any{}},
			"serverInfo": map[string]any{"name": "yari", "version": "test"}}
	case "tools/list":
		result = map[string]any{"tools": []any{}}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": msg.ID, "result": result})
}

func (r *recorder) sawModelKey(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.llm {
		if strings.Contains(c, key) {
			return true
		}
	}
	return false
}

func (r *recorder) sawTools(token, session string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.mcp {
		if c == "Bearer "+token+" "+session {
			return true
		}
	}
	return false
}

// Every built-in harness, started the way a session starts it in a real hardened sandbox, sends
// its model requests to the gateway with the session key and connects to the yari tools with the
// session token. Nothing else is configured for it, so this is the whole wiring.
func TestEveryBuiltInHarnessReachesTheGatewayAndTools(t *testing.T) {
	h := newSessionHarness(t)
	w := dockerWorker(t, h)
	rec := newRecorder(t)
	w.Config.LLMBaseURL, w.Config.MCPURL = rec.base, rec.base+"/mcp"
	lctx, lcancel := context.WithCancel(context.Background())
	defer lcancel()
	go func() { _ = jobs.ListenForCommands(lctx, h.pool, h.live) }()

	for _, hs := range harness.BuiltIns() {
		t.Run(hs.ID, func(t *testing.T) {
			goal := ""
			if hs.AcceptsPrompt() {
				goal = "Say hello in one word."
			}
			args, _ := h.startWith(&yariv1.StartSessionRequest{EnvironmentId: h.org.DevEnvID.String(), Harness: hs.ID, Goal: goal})
			done := make(chan struct{})
			go func() {
				defer close(done)
				h.work(w, args)
			}()
			session := args.SessionID.String()
			key := "sk-fake-" + strings.ReplaceAll(session, "-", "")

			c := h.attach(t, session)
			defer c.CloseNow()
			go func() { // keep reading so the terminal never blocks on a full client
				for {
					if _, _, err := c.Read(context.Background()); err != nil {
						return
					}
				}
			}()
			typed := time.Now()
			deadline := time.Now().Add(120 * time.Second)
			for !(rec.sawModelKey(key) && rec.sawTools(args.MCPToken, session)) && time.Now().Before(deadline) {
				// A harness without a first instruction gets one typed, as a person would: the
				// text, then Enter on its own, so it is not taken for a paste.
				if !hs.AcceptsPrompt() && time.Since(typed) > 4*time.Second {
					typed = time.Now()
					_ = c.Write(context.Background(), websocket.MessageBinary, []byte("Say hello in one word."))
					time.Sleep(500 * time.Millisecond)
					_ = c.Write(context.Background(), websocket.MessageBinary, []byte("\r"))
				}
				time.Sleep(250 * time.Millisecond)
			}
			require.True(t, rec.sawModelKey(key), "%s sent no model request with the session key to the gateway", hs.Name)
			require.True(t, rec.sawTools(args.MCPToken, session), "%s did not connect to the yari tools with the session token", hs.Name)

			_, err := h.owner.StopSession(context.Background(), connect.NewRequest(&yariv1.StopSessionRequest{SessionId: session}))
			require.NoError(t, err)
			select {
			case <-done:
			case <-time.After(60 * time.Second):
				t.Fatal("the session did not stop")
			}
			require.Zero(t, sessionContainers(t, w, session), "the sandbox container is gone")
		})
	}
}
