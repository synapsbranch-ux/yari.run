package term_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/require"

	"github.com/synapsbranch-ux/yari.run/internal/term"
)

const key = "ysk_0123456789abcdefghijklmnopqrstuvwxyz"

func newServer(t *testing.T) (*term.Server, *httptest.Server) {
	t.Helper()
	s, err := term.New(key, []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir()})
	require.NoError(t, err)
	hs := httptest.NewServer(s.Handler())
	t.Cleanup(hs.Close)
	t.Cleanup(func() { s.Stop(time.Second) })
	return s, hs
}

func dial(t *testing.T, hs *httptest.Server, bearer string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	h := http.Header{}
	if bearer != "" {
		h.Set("Authorization", "Bearer "+bearer)
	}
	return websocket.Dial(ctx, "ws"+strings.TrimPrefix(hs.URL, "http")+"/attach", &websocket.DialOptions{HTTPHeader: h})
}

// readUntil reads binary frames until the accumulated output contains want.
func readUntil(t *testing.T, c *websocket.Conn, want string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var out strings.Builder
	for !strings.Contains(out.String(), want) {
		typ, data, err := c.Read(ctx)
		require.NoError(t, err, "waiting for %q, got %q", want, out.String())
		if typ == websocket.MessageBinary {
			out.Write(data)
		}
	}
	return out.String()
}

func TestKeyIsRequired(t *testing.T) {
	_, err := term.New("short", nil)
	require.Error(t, err)

	_, hs := newServer(t)
	for _, path := range []string{"/status", "/wait", "/attach"} {
		resp, err := http.Get(hs.URL + path)
		require.NoError(t, err)
		_ = resp.Body.Close()
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, path)
	}
	_, resp, err := dial(t, hs, "ysk_wrong-key-wrong-key-wrong-key-wrong")
	require.Error(t, err)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	resp, err = http.Get(hs.URL + "/health")
	require.NoError(t, err)
	_ = resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestInteractiveShellInARealPTY(t *testing.T) {
	s, hs := newServer(t)
	require.NoError(t, s.Start(term.StartRequest{Argv: []string{"/bin/sh"}, Env: map[string]string{"PS1": "yari$ "}, Cols: 80, Rows: 24}))
	require.ErrorContains(t, s.Start(term.StartRequest{Argv: []string{"/bin/sh"}}), "already started")

	c, _, err := dial(t, hs, key)
	require.NoError(t, err)
	defer c.CloseNow()
	ctx := context.Background()

	// A PTY: the shell sees a terminal, and resize reaches it.
	resize, _ := json.Marshal(term.Control{Type: "resize", Cols: 100, Rows: 30})
	require.NoError(t, c.Write(ctx, websocket.MessageText, resize))
	require.NoError(t, c.Write(ctx, websocket.MessageBinary, []byte("test -t 0 && echo IS_A_TTY; stty size\r")))
	readUntil(t, c, "30 100")
	require.Equal(t, 1, s.Status().Clients)

	// A second client gets the replay and the same live session.
	c2, _, err := dial(t, hs, key)
	require.NoError(t, err)
	defer c2.CloseNow()
	readUntil(t, c2, "IS_A_TTY")
	require.NoError(t, c2.Write(ctx, websocket.MessageBinary, []byte("echo from-$((40+2))\r")))
	readUntil(t, c, "from-42")

	// Exit is reported to attached clients and by /wait.
	require.NoError(t, c.Write(ctx, websocket.MessageBinary, []byte("exit 3\r")))
	rctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for {
		typ, data, err := c.Read(rctx)
		require.NoError(t, err)
		if typ == websocket.MessageText {
			var ctl term.Control
			require.NoError(t, json.Unmarshal(data, &ctl))
			require.Equal(t, "exit", ctl.Type)
			require.Equal(t, 3, ctl.Code)
			break
		}
	}
	req, _ := http.NewRequest(http.MethodGet, hs.URL+"/wait", nil)
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	var st term.Status
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&st))
	require.Equal(t, term.Status{State: term.StateExited, ExitCode: 3}, st)
}

func TestStopEndsTheHarness(t *testing.T) {
	s, _ := newServer(t)
	require.NoError(t, s.Start(term.StartRequest{Argv: []string{"/bin/sh", "-c", "sleep 600"}}))
	require.Equal(t, term.StateRunning, s.Status().State)
	s.Stop(2 * time.Second)
	require.Eventually(t, func() bool { return s.Status().State == term.StateExited }, 5*time.Second, 20*time.Millisecond)
}

func TestTheKeyIsNotPassedToTheHarness(t *testing.T) {
	s, hs := newServer(t)
	require.NoError(t, s.Start(term.StartRequest{Argv: []string{"/bin/sh", "-c", "env; sleep 5"}}))
	c, _, err := dial(t, hs, key)
	require.NoError(t, err)
	defer c.CloseNow()
	out := readUntil(t, c, "PATH=")
	require.NotContains(t, out, key)
}

// A client that attaches before the harness starts waits for it instead of being turned away.
func TestAttachBeforeStartWaits(t *testing.T) {
	s, hs := newServer(t)
	c, _, err := dial(t, hs, key)
	require.NoError(t, err)
	defer c.CloseNow()
	time.Sleep(100 * time.Millisecond)
	require.NoError(t, s.Start(term.StartRequest{Argv: []string{"/bin/sh", "-c", "echo hello-late; sleep 5"}}))
	readUntil(t, c, "hello-late")
}
