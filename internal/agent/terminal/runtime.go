// Package terminal is the agent.Runtime that runs a harness in the sandbox's real terminal.
//
// The sandbox runs yari-term (internal/term). This runtime waits for it, writes the harness
// configuration into the sandbox, starts the harness in the PTY with the session secrets as its
// process environment, and then waits for it to exit. People drive the harness themselves through
// the terminal; the runtime never types into it.
package terminal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/synapsbranch-ux/yari.run/internal/agent"
	"github.com/synapsbranch-ux/yari.run/internal/agent/harness"
	"github.com/synapsbranch-ux/yari.run/internal/mcpserver"
	"github.com/synapsbranch-ux/yari.run/internal/sandbox"
	"github.com/synapsbranch-ux/yari.run/internal/term"
)

// Runtime implements agent.Runtime.
type Runtime struct {
	// ReadyTimeout bounds the wait for the terminal server. Defaults to 60s.
	ReadyTimeout time.Duration
	// Client is used for short requests. Defaults to a client with a 15s timeout.
	Client *http.Client
}

// Name implements agent.Runtime.
func (r *Runtime) Name() string { return "terminal" }

func (r *Runtime) client() *http.Client {
	if r.Client != nil {
		return r.Client
	}
	return &http.Client{Timeout: 15 * time.Second}
}

// Start implements agent.Runtime.
func (r *Runtime) Start(ctx context.Context, spec agent.SessionSpec, sb sandbox.Sandbox) (agent.Run, error) {
	base := sb.Endpoint()
	if base == "" {
		return nil, errors.New("terminal: the sandbox has no endpoint on the sandbox network")
	}
	if err := r.waitReady(ctx, base); err != nil {
		return nil, err
	}
	if res, err := sb.Exec(ctx, []string{"mkdir", "-p", sandbox.HomeDir, sandbox.ProjectDir}, sandbox.ExecOptions{Dir: "/", Timeout: 30 * time.Second}); err != nil || res.ExitCode != 0 {
		return nil, fmt.Errorf("terminal: prepare the home directory: %v %s", err, res.Stderr)
	}

	rules := spec.Rules
	if rules != "" && spec.EnvironmentID != "" {
		rules += "\nYour Environment id is " + spec.EnvironmentID + ". Pass it to the yari tools.\n"
	}
	launch, err := spec.Harness.Launch(harness.Session{
		ID: spec.SessionID, Model: spec.Model, LLMBaseURL: spec.LLMBaseURL, LLMKey: spec.LLMKey,
		MCPURL: spec.MCPURL, MCPToken: spec.MCPToken, MCPHeader: mcpserver.SessionHeader,
		Prompt: spec.Goal, Rules: rules, Home: sandbox.HomeDir, ProjectDir: sandbox.ProjectDir,
	})
	if err != nil {
		return nil, err
	}
	for _, p := range launch.SortedFiles() {
		if err := sb.WriteFile(ctx, p, launch.Files[p]); err != nil {
			return nil, fmt.Errorf("terminal: write the %s configuration: %w", spec.Harness.Name, err)
		}
	}
	body, err := json.Marshal(term.StartRequest{Argv: launch.Argv, Env: launch.Env, Dir: sandbox.ProjectDir})
	if err != nil {
		return nil, err
	}
	if _, err := r.call(ctx, spec.SandboxKey, http.MethodPost, base+"/start", body); err != nil {
		return nil, fmt.Errorf("terminal: start %s: %w", spec.Harness.Name, err)
	}

	run := &run{r: r, base: base, key: spec.SandboxKey, name: spec.Harness.Name, events: make(chan agent.Event, 8), done: make(chan error, 1)}
	run.emit(agent.EventStatus, spec.Harness.Name+" started in the session terminal", map[string]any{"state": "started", "harness": spec.Harness.ID})
	go run.wait(ctx)
	return run, nil
}

func (r *Runtime) waitReady(ctx context.Context, base string) error {
	timeout := r.ReadyTimeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/health", nil)
		resp, err := r.client().Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("terminal: the sandbox terminal server did not come up: %w", ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func (r *Runtime) call(ctx context.Context, key, method, url string, body []byte) ([]byte, error) {
	return do(ctx, r.client(), key, method, url, body)
}

func do(ctx context.Context, c *http.Client, key, method, url string, body []byte) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, bytes.TrimSpace(out))
	}
	return out, nil
}

type run struct {
	r      *Runtime
	base   string
	key    string
	name   string
	events chan agent.Event
	done   chan error
}

func (x *run) Events() <-chan agent.Event { return x.events }
func (x *run) Done() <-chan error         { return x.done }

// Stop implements agent.Run.
func (x *run) Stop(ctx context.Context) error {
	_, err := x.r.call(ctx, x.key, http.MethodPost, x.base+"/stop", []byte("{}"))
	return err
}

func (x *run) emit(kind agent.EventKind, summary string, raw map[string]any) {
	b, _ := json.Marshal(raw)
	x.events <- agent.Event{Kind: kind, Location: agent.LocationSandbox, Summary: summary, Raw: b, At: time.Now()}
}

// wait blocks on /wait until the harness exits. Connection errors are retried: the server keeps
// running while the harness does.
func (x *run) wait(ctx context.Context) {
	defer close(x.events)
	long := &http.Client{} // no timeout: /wait returns when the harness exits
	failures := 0
	for {
		out, err := do(ctx, long, x.key, http.MethodGet, x.base+"/wait", nil)
		if err != nil && ctx.Err() == nil {
			if failures++; failures >= 30 {
				x.emit(agent.EventError, "the sandbox terminal server stopped responding", map[string]any{"error": err.Error()})
				x.done <- fmt.Errorf("the sandbox stopped responding: %w", err)
				return
			}
		}
		if err == nil {
			failures = 0
			var st term.Status
			if json.Unmarshal(out, &st) == nil && st.State == term.StateExited {
				raw := map[string]any{"state": "exited", "exit_code": st.ExitCode}
				if st.ExitCode == 0 {
					x.emit(agent.EventStatus, fmt.Sprintf("%s exited", x.name), raw)
					x.done <- nil
				} else {
					x.emit(agent.EventStatus, fmt.Sprintf("%s exited with code %d", x.name, st.ExitCode), raw)
					x.done <- fmt.Errorf("%s exited with code %d", x.name, st.ExitCode)
				}
				return
			}
		}
		select {
		case <-ctx.Done():
			x.done <- nil
			return
		case <-time.After(time.Second):
		}
	}
}
