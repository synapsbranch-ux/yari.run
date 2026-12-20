// Package agent defines how yari.run runs a coding agent harness in a session. The harness
// (OpenCode by default, or Claude Code, Codex, Gemini CLI, or an organization's own) owns
// planning, tool calling, file editing, context management, the agent loop and its own terminal
// UI. yari.run owns the sandbox, the model gateway, the tools exposed over MCP, the step log and
// the approvals. There is no agent loop and no model client in this repository.
//
// This package must never import internal/db or the provider packages.
package agent

import (
	"context"
	"encoding/json"
	"time"

	"github.com/synapsbranch-ux/yari.run/internal/agent/harness"
	"github.com/synapsbranch-ux/yari.run/internal/sandbox"
)

// SessionSpec is everything a Runtime needs to start one Agent Session.
type SessionSpec struct {
	SessionID string
	// EnvironmentID is the Environment the agent works on. It is not a secret.
	EnvironmentID string
	// Goal is the optional first instruction, typed into the harness when it starts.
	Goal       string
	Rules      string // yari.run operating rules, from agent/prompts/system.md
	Model      string // gateway alias
	LLMBaseURL string // LiteLLM URL as seen from inside yari-agent-net
	LLMKey     string // session virtual key (secret)
	MCPURL     string // yari MCP URL as seen from inside yari-agent-net
	MCPToken   string // session yari API token (secret)
	// SandboxKey protects the terminal server inside the sandbox (secret). The container gets it
	// as environment; the worker and the API use it to talk to the server.
	SandboxKey string
	Harness    harness.Harness
}

// Secrets returns the secret values of the spec, for redaction.
func (s SessionSpec) Secrets() []string {
	var out []string
	for _, v := range []string{s.SandboxKey, s.LLMKey, s.MCPToken} {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

// EventKind classifies a session event.
type EventKind string

// Event kinds.
const (
	EventMessage     EventKind = "message"
	EventAction      EventKind = "action"
	EventObservation EventKind = "observation"
	EventError       EventKind = "error"
	EventStatus      EventKind = "status"
)

// Locations of an action.
const (
	LocationSandbox = "sandbox" // built-in harness tools running in the container
	LocationYari    = "yari"    // yari.run tools reached over MCP
	LocationNone    = "none"
)

// Event is one session event in yari.run's own shape.
type Event struct {
	ExternalID string
	Kind       EventKind
	Tool       string
	Location   string
	Summary    string
	Raw        json.RawMessage
	At         time.Time
}

// Run is one running Agent Session.
type Run interface {
	// Events streams lifecycle events. It is closed when the run ends.
	Events() <-chan Event
	// Stop ends the harness.
	Stop(ctx context.Context) error
	// Done receives exactly one value when the run ends: nil for a clean end or a stop.
	Done() <-chan error
}

// Runtime starts runs.
type Runtime interface {
	Name() string
	Start(ctx context.Context, spec SessionSpec, sb sandbox.Sandbox) (Run, error)
}
