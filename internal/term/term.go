// Package term is the terminal server that runs inside every Agent Session sandbox.
//
// It owns one pseudo terminal (PTY) and the harness process attached to it, for example the
// OpenCode, Claude Code or Codex terminal UI, exactly as the harness ships it. People see and type
// into that terminal from the workbench: the API relays a websocket to /attach. The server keeps
// the harness running when nobody is attached, so a reload or a second tab picks up the same
// session, and it replays recent output on attach.
//
// Every endpoint except /health needs the sandbox key as a bearer token. The key is generated per
// session and only the worker and the API know it. The harness itself is started by the worker
// with POST /start, which carries the session-scoped model key and yari token in the request
// body, so they are never container environment.
package term

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/coder/websocket"
	"github.com/creack/pty"
)

// Process states.
const (
	StateIdle    = "idle"
	StateRunning = "running"
	StateExited  = "exited"
)

// ReplayBytes is how much recent output a new attach receives first.
const ReplayBytes = 512 << 10

// StartRequest starts the harness. It is accepted once.
type StartRequest struct {
	Argv []string          `json:"argv"`
	Env  map[string]string `json:"env,omitempty"`
	Dir  string            `json:"dir,omitempty"`
	Cols uint16            `json:"cols,omitempty"`
	Rows uint16            `json:"rows,omitempty"`
}

// Status is the state of the harness process.
type Status struct {
	State    string `json:"state"`
	ExitCode int    `json:"exit_code"`
	Clients  int    `json:"clients"`
}

// Control is a JSON text message on the attach websocket. Clients send resize; the server sends
// exit when the harness ends.
type Control struct {
	Type string `json:"type"` // resize, exit
	Cols uint16 `json:"cols,omitempty"`
	Rows uint16 `json:"rows,omitempty"`
	Code int    `json:"code,omitempty"`
}

// Server is the terminal server. Create it with New.
type Server struct {
	key     string
	baseEnv []string

	mu       sync.Mutex
	state    string
	exitCode int
	cmd      *exec.Cmd
	ptmx     *os.File
	replay   []byte
	subs     map[*subscriber]struct{}
	started  chan struct{}
	exited   chan struct{}
	cols     uint16
	rows     uint16
}

type subscriber struct {
	out  chan []byte
	gone chan struct{}
	once sync.Once
}

func (s *subscriber) drop() { s.once.Do(func() { close(s.gone) }) }

// New returns a server that accepts key as the bearer token. baseEnv is the environment every
// harness inherits (normally the container environment without the key).
func New(key string, baseEnv []string) (*Server, error) {
	if len(key) < 32 {
		return nil, errors.New("term: the sandbox key must be at least 32 characters")
	}
	return &Server{key: key, baseEnv: baseEnv, state: StateIdle, subs: map[*subscriber]struct{}{}, started: make(chan struct{}), exited: make(chan struct{})}, nil
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok") })
	mux.Handle("POST /start", s.auth(http.HandlerFunc(s.handleStart)))
	mux.Handle("GET /status", s.auth(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Status()) })))
	mux.Handle("GET /wait", s.auth(http.HandlerFunc(s.handleWait)))
	mux.Handle("POST /stop", s.auth(http.HandlerFunc(s.handleStop)))
	mux.Handle("GET /attach", s.auth(http.HandlerFunc(s.handleAttach)))
	return mux
}

func (s *Server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || subtle.ConstantTimeCompare([]byte(got), []byte(s.key)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// Status returns the current state.
func (s *Server) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{State: s.state, ExitCode: s.exitCode, Clients: len(s.subs)}
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	var req StartRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.Start(req); err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, errStarted) {
			code = http.StatusConflict
		}
		http.Error(w, err.Error(), code)
		return
	}
	writeJSON(w, s.Status())
}

var errStarted = errors.New("term: the harness was already started")

// Start launches the harness in a new PTY. It can be called once.
func (s *Server) Start(req StartRequest) error {
	if len(req.Argv) == 0 || req.Argv[0] == "" {
		return errors.New("term: argv is required")
	}
	if req.Cols == 0 || req.Rows == 0 {
		req.Cols, req.Rows = 120, 36
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != StateIdle {
		return errStarted
	}
	cmd := exec.Command(req.Argv[0], req.Argv[1:]...)
	cmd.Dir = req.Dir
	env := append([]string{}, s.baseEnv...)
	env = append(env, "TERM=xterm-256color", "COLORTERM=truecolor")
	for k, v := range req.Env {
		if k == "" || strings.ContainsAny(k, "=\x00") {
			return fmt.Errorf("term: invalid environment variable name %q", k)
		}
		env = append(env, k+"="+v)
	}
	cmd.Env = env
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: req.Cols, Rows: req.Rows})
	if err != nil {
		return fmt.Errorf("term: start %s: %w", req.Argv[0], err)
	}
	s.cmd, s.ptmx, s.state, s.cols, s.rows = cmd, ptmx, StateRunning, req.Cols, req.Rows
	close(s.started)
	go s.pump()
	return nil
}

// pump copies harness output to the replay buffer and every subscriber, then records the exit.
func (s *Server) pump() {
	buf := make([]byte, 32<<10)
	for {
		n, err := s.ptmx.Read(buf)
		if n > 0 {
			chunk := append([]byte(nil), buf[:n]...)
			s.mu.Lock()
			s.replay = append(s.replay, chunk...)
			if over := len(s.replay) - ReplayBytes; over > 0 {
				s.replay = append([]byte(nil), s.replay[over:]...)
			}
			for sub := range s.subs {
				select {
				case sub.out <- chunk:
				default:
					// A client that cannot keep up is dropped rather than stalling the harness.
					delete(s.subs, sub)
					sub.drop()
				}
			}
			s.mu.Unlock()
		}
		if err != nil {
			break
		}
	}
	err := s.cmd.Wait()
	code := 0
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else {
			code = -1
		}
	}
	s.mu.Lock()
	s.state, s.exitCode = StateExited, code
	_ = s.ptmx.Close()
	for sub := range s.subs {
		sub.drop()
	}
	s.subs = map[*subscriber]struct{}{}
	s.mu.Unlock()
	close(s.exited)
	slog.Info("harness exited", "code", code)
}

func (s *Server) handleWait(w http.ResponseWriter, r *http.Request) {
	select {
	case <-s.exited:
	case <-r.Context().Done():
		return
	}
	writeJSON(w, s.Status())
}

// Stop asks the harness to end: SIGHUP and SIGTERM to its process group, then SIGKILL after grace.
func (s *Server) Stop(grace time.Duration) {
	s.mu.Lock()
	cmd, running := s.cmd, s.state == StateRunning
	s.mu.Unlock()
	if !running || cmd.Process == nil {
		return
	}
	pgid := -cmd.Process.Pid
	_ = syscall.Kill(pgid, syscall.SIGHUP)
	_ = syscall.Kill(pgid, syscall.SIGTERM)
	select {
	case <-s.exited:
	case <-time.After(grace):
		_ = syscall.Kill(pgid, syscall.SIGKILL)
	}
}

func (s *Server) handleStop(w http.ResponseWriter, _ *http.Request) {
	s.Stop(5 * time.Second)
	writeJSON(w, s.Status())
}

func (s *Server) resize(cols, rows uint16) {
	if cols == 0 || rows == 0 || cols > 1000 || rows > 500 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != StateRunning {
		return
	}
	if cols == s.cols && rows == s.rows {
		// Same size: nudge it so the harness gets SIGWINCH and redraws for the new client.
		_ = pty.Setsize(s.ptmx, &pty.Winsize{Cols: cols, Rows: rows - 1})
	}
	_ = pty.Setsize(s.ptmx, &pty.Winsize{Cols: cols, Rows: rows})
	s.cols, s.rows = cols, rows
}

func (s *Server) handleAttach(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		// The API relays this socket and authenticates people; the server is only reachable on the
		// sandbox network with the sandbox key.
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}
	conn.SetReadLimit(1 << 20)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// A person can connect while the worker is still starting the harness: wait for it.
	select {
	case <-s.started:
	case <-ctx.Done():
		return
	}
	s.mu.Lock()
	if s.state != StateRunning {
		st := Status{State: s.state, ExitCode: s.exitCode}
		s.mu.Unlock()
		if st.State == StateExited {
			_ = sendControl(ctx, conn, Control{Type: "exit", Code: st.ExitCode})
		}
		_ = conn.Close(websocket.StatusNormalClosure, st.State)
		return
	}
	sub := &subscriber{out: make(chan []byte, 1024), gone: make(chan struct{})}
	replay := append([]byte(nil), s.replay...)
	s.subs[sub] = struct{}{}
	ptmx := s.ptmx
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subs, sub)
		s.mu.Unlock()
	}()

	if len(replay) > 0 {
		if err := conn.Write(ctx, websocket.MessageBinary, replay); err != nil {
			return
		}
	}

	// Input and resize from the client.
	go func() {
		defer cancel()
		for {
			typ, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			switch typ {
			case websocket.MessageBinary:
				if _, err := ptmx.Write(data); err != nil {
					return
				}
			case websocket.MessageText:
				var c Control
				if json.Unmarshal(data, &c) == nil && c.Type == "resize" {
					s.resize(c.Cols, c.Rows)
				}
			}
		}
	}()

	for {
		select {
		case chunk := <-sub.out:
			if err := conn.Write(ctx, websocket.MessageBinary, chunk); err != nil {
				return
			}
		case <-sub.gone:
			// Flush what is left, then report the exit if that is why.
		flush:
			for {
				select {
				case chunk := <-sub.out:
					_ = conn.Write(ctx, websocket.MessageBinary, chunk)
				default:
					break flush
				}
			}
			st := s.Status()
			if st.State == StateExited {
				_ = sendControl(ctx, conn, Control{Type: "exit", Code: st.ExitCode})
				_ = conn.Close(websocket.StatusNormalClosure, "the harness exited")
			} else {
				_ = conn.Close(websocket.StatusPolicyViolation, "the client fell behind")
			}
			return
		case <-ctx.Done():
			_ = conn.Close(websocket.StatusNormalClosure, "")
			return
		}
	}
}

func sendControl(ctx context.Context, conn *websocket.Conn, c Control) error {
	b, _ := json.Marshal(c)
	return conn.Write(ctx, websocket.MessageText, b)
}
