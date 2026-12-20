// Package harness knows the coding agent harnesses a session can run and how to wire each one to
// the session's model gateway key and yari tools.
//
// A harness runs as it ships, in its own terminal UI, inside the session sandbox (D-024, D-030).
// yari.run does not wrap or replace its interface. It only writes the harness's configuration
// files and gives it the session-scoped secrets as environment of the harness process.
package harness

import (
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
)

// Protocol is the model API a harness speaks.
type Protocol string

// Protocols.
const (
	ProtocolOpenAI    Protocol = "openai"
	ProtocolAnthropic Protocol = "anthropic"
	ProtocolGemini    Protocol = "gemini"
)

// Valid reports whether p is a known protocol.
func (p Protocol) Valid() bool {
	return p == ProtocolOpenAI || p == ProtocolAnthropic || p == ProtocolGemini
}

// Built-in harness ids. They are stored in agent_sessions.runtime.
const (
	OpenCode   = "opencode"
	ClaudeCode = "claude-code"
	Codex      = "codex"
	GeminiCLI  = "gemini-cli"
	// Custom marks an organization harness in agent_sessions.runtime.
	Custom = "custom"
	// Default is the harness a session gets when none is chosen.
	Default = OpenCode
)

// Harness describes one harness.
type Harness struct {
	ID          string
	Name        string
	Description string
	BuiltIn     bool
	// Image is empty for built-in harnesses, which ship in the agent image.
	Image    string
	Command  []string
	Protocol Protocol
}

// Session is what a harness is wired to.
type Session struct {
	ID         string
	Model      string // gateway alias
	LLMBaseURL string // LiteLLM URL on the sandbox network, without /v1
	LLMKey     string // session virtual key (secret)
	MCPURL     string // yari MCP URL on the sandbox network
	MCPToken   string // session yari token (secret)
	MCPHeader  string // header that carries the session id to the MCP server
	Prompt     string // optional first instruction
	Rules      string // yari.run operating rules, written where the harness reads global instructions
	Home       string // HOME inside the sandbox
	ProjectDir string // working directory inside the sandbox
}

// Launch is everything needed to start a harness in a sandbox.
type Launch struct {
	Argv []string
	// Env is the harness process environment. It holds the session secrets and is sent to the
	// terminal server, never set on the container.
	Env map[string]string
	// Files are written into the sandbox before the harness starts, by absolute path.
	Files map[string][]byte
}

// BuiltIns returns the built-in harnesses, default first.
func BuiltIns() []Harness {
	return []Harness{
		{ID: OpenCode, Name: "OpenCode", BuiltIn: true, Command: []string{"opencode"}, Protocol: ProtocolOpenAI,
			Description: "Open source coding agent for the terminal. The default."},
		{ID: ClaudeCode, Name: "Claude Code", BuiltIn: true, Command: []string{"claude"}, Protocol: ProtocolAnthropic,
			Description: "Anthropic's coding agent for the terminal."},
		{ID: Codex, Name: "Codex", BuiltIn: true, Command: []string{"codex"}, Protocol: ProtocolOpenAI,
			Description: "OpenAI's coding agent for the terminal."},
		{ID: GeminiCLI, Name: "Gemini CLI", BuiltIn: true, Command: []string{"gemini"}, Protocol: ProtocolGemini,
			Description: "Google's coding agent for the terminal."},
	}
}

// BuiltIn returns the built-in harness with that id.
func BuiltIn(id string) (Harness, bool) {
	for _, h := range BuiltIns() {
		if h.ID == id {
			return h, true
		}
	}
	return Harness{}, false
}

// Launch returns how to start h for the session.
func (h Harness) Launch(s Session) (Launch, error) {
	if len(h.Command) == 0 {
		return Launch{}, fmt.Errorf("harness %q has no command", h.Name)
	}
	if !h.Protocol.Valid() {
		return Launch{}, fmt.Errorf("harness %q has an unknown protocol %q", h.Name, h.Protocol)
	}
	l := Launch{Argv: append([]string{}, h.Command...), Env: baseEnv(s, h.Protocol), Files: map[string][]byte{}}
	rules := map[string]string{
		OpenCode: ".config/opencode/AGENTS.md", ClaudeCode: ".claude/CLAUDE.md", Codex: ".codex/AGENTS.md", GeminiCLI: ".gemini/GEMINI.md",
	}[h.ID]
	if !h.BuiltIn || rules == "" {
		rules = ".yari/AGENTS.md"
		l.Env["YARI_RULES_FILE"] = path.Join(s.Home, rules)
	}
	if s.Rules != "" {
		l.Files[path.Join(s.Home, rules)] = []byte(s.Rules)
	}
	var err error
	switch {
	case !h.BuiltIn:
		// An organization harness gets the standard variables of its protocol and the YARI_*
		// variables, and configures itself from them. There is no common flag for a first
		// instruction, so it is in YARI_PROMPT for the command to use.
		if s.Prompt != "" {
			l.Env["YARI_PROMPT"] = s.Prompt
		}
	case h.ID == OpenCode:
		err = openCode(s, &l)
	case h.ID == ClaudeCode:
		err = claudeCode(s, &l)
	case h.ID == Codex:
		codex(s, &l)
	case h.ID == GeminiCLI:
		err = gemini(s, &l)
	default:
		return Launch{}, fmt.Errorf("unknown built-in harness %q", h.ID)
	}
	return l, err
}

// baseEnv is the environment every harness gets.
func baseEnv(s Session, p Protocol) map[string]string {
	env := map[string]string{
		"HOME":              s.Home,
		"YARI_SESSION_ID":   s.ID,
		"YARI_MODEL":        s.Model,
		"YARI_LLM_BASE_URL": s.LLMBaseURL,
		"YARI_LLM_KEY":      s.LLMKey,
		"YARI_MCP_URL":      s.MCPURL,
		"YARI_MCP_TOKEN":    s.MCPToken,
	}
	switch p {
	case ProtocolOpenAI:
		env["OPENAI_BASE_URL"] = s.LLMBaseURL + "/v1"
		env["OPENAI_API_KEY"] = s.LLMKey
	case ProtocolAnthropic:
		env["ANTHROPIC_BASE_URL"] = s.LLMBaseURL
		env["ANTHROPIC_AUTH_TOKEN"] = s.LLMKey
	case ProtocolGemini:
		env["GOOGLE_GEMINI_BASE_URL"] = s.LLMBaseURL
		env["GEMINI_API_KEY"] = s.LLMKey
	}
	return env
}

func mustJSON(v any) ([]byte, error) { return json.MarshalIndent(v, "", "  ") }

// openCode: a "yari" provider (OpenAI compatible, bundled in OpenCode) pointing at the gateway, the
// session model as default, and the yari MCP server. Secrets stay in the environment through
// OpenCode's {env:NAME} substitution.
func openCode(s Session, l *Launch) error {
	cfg := map[string]any{
		"$schema":           "https://opencode.ai/config.json",
		"autoupdate":        false,
		"share":             "disabled",
		"model":             "yari/" + s.Model,
		"small_model":       "yari/" + s.Model,
		"enabled_providers": []string{"yari"},
		"provider": map[string]any{
			"yari": map[string]any{
				"npm":  "@ai-sdk/openai-compatible",
				"name": "yari gateway",
				"options": map[string]any{
					"baseURL": "{env:YARI_LLM_BASE_URL}/v1",
					"apiKey":  "{env:YARI_LLM_KEY}",
				},
				"models": map[string]any{s.Model: map[string]any{"name": s.Model}},
			},
		},
		"mcp": map[string]any{
			"yari": map[string]any{
				"type":    "remote",
				"url":     s.MCPURL,
				"enabled": true,
				"headers": map[string]string{"Authorization": "Bearer {env:YARI_MCP_TOKEN}", s.MCPHeader: s.ID},
			},
		},
	}
	b, err := mustJSON(cfg)
	if err != nil {
		return err
	}
	l.Files[path.Join(s.Home, ".config/opencode/opencode.json")] = b
	l.Env["OPENCODE_DISABLE_MODELS_FETCH"] = "true"
	l.Env["OPENCODE_DISABLE_DEFAULT_PLUGINS"] = "true"
	l.Argv = append(l.Argv, s.ProjectDir)
	if s.Prompt != "" {
		l.Argv = append(l.Argv, "--prompt", s.Prompt)
	}
	return nil
}

// claudeCode: the gateway through ANTHROPIC_BASE_URL and a bearer token, onboarding and the folder
// trust prompt already answered, and the yari MCP server from a config file. Claude Code expands
// ${NAME} in MCP configuration, so the token stays in the environment.
func claudeCode(s Session, l *Launch) error {
	state, err := mustJSON(map[string]any{
		"hasCompletedOnboarding": true,
		"theme":                  "dark",
		"projects": map[string]any{
			s.ProjectDir: map[string]any{"hasTrustDialogAccepted": true, "hasCompletedProjectOnboarding": true},
		},
	})
	if err != nil {
		return err
	}
	mcp, err := mustJSON(map[string]any{"mcpServers": map[string]any{
		"yari": map[string]any{"type": "http", "url": s.MCPURL,
			"headers": map[string]string{"Authorization": "Bearer ${YARI_MCP_TOKEN}", s.MCPHeader: s.ID}},
	}})
	if err != nil {
		return err
	}
	mcpPath := path.Join(s.Home, ".yari/claude-mcp.json")
	l.Files[path.Join(s.Home, ".claude.json")] = state
	l.Files[mcpPath] = mcp
	l.Env["ANTHROPIC_MODEL"] = s.Model
	l.Env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] = s.Model
	// --mcp-config takes several values, so the prompt goes before it.
	if s.Prompt != "" {
		l.Argv = append(l.Argv, s.Prompt)
	}
	l.Argv = append(l.Argv, "--mcp-config", mcpPath)
	return nil
}

func tomlString(v string) string {
	b, _ := json.Marshal(v) // a JSON string is a valid TOML basic string for these values
	return string(b)
}

// codex: a "yari" model provider on the gateway (Responses API), the yari MCP server with the
// token read from the environment, and the project trusted. Codex's own bubblewrap sandbox cannot
// work in an unprivileged container; the sandbox container is the isolation boundary, so Codex
// runs with full access inside it and still asks before acting (approval on request).
func codex(s Session, l *Launch) {
	var b strings.Builder
	fmt.Fprintf(&b, "model = %s\n", tomlString(s.Model))
	b.WriteString("model_provider = \"yari\"\n")
	b.WriteString("check_for_update_on_startup = false\n")
	b.WriteString("sandbox_mode = \"danger-full-access\"\n")
	b.WriteString("approval_policy = \"on-request\"\n\n")
	b.WriteString("[model_providers.yari]\nname = \"yari gateway\"\n")
	fmt.Fprintf(&b, "base_url = %s\n", tomlString(s.LLMBaseURL+"/v1"))
	b.WriteString("env_key = \"YARI_LLM_KEY\"\nwire_api = \"responses\"\n\n")
	b.WriteString("[mcp_servers.yari]\n")
	fmt.Fprintf(&b, "url = %s\n", tomlString(s.MCPURL))
	b.WriteString("bearer_token_env_var = \"YARI_MCP_TOKEN\"\n")
	fmt.Fprintf(&b, "http_headers = { %s = %s }\n\n", tomlString(s.MCPHeader), tomlString(s.ID))
	fmt.Fprintf(&b, "[projects.%s]\ntrust_level = \"trusted\"\n\n", tomlString(s.ProjectDir))
	b.WriteString("[analytics]\nenabled = false\n\n[feedback]\nenabled = false\n")
	l.Files[path.Join(s.Home, ".codex/config.toml")] = []byte(b.String())
	if s.Prompt != "" {
		l.Argv = append(l.Argv, s.Prompt)
	}
}

// gemini: API key auth against the gateway's Gemini-compatible endpoint, updates and usage
// statistics off, and the yari MCP server. Gemini CLI expands $NAME in settings.
func gemini(s Session, l *Launch) error {
	settings, err := mustJSON(map[string]any{
		"general":  map[string]any{"disableAutoUpdate": true, "disableUpdateNag": true},
		"privacy":  map[string]any{"usageStatisticsEnabled": false},
		"security": map[string]any{"auth": map[string]any{"selectedType": "gemini-api-key"}, "folderTrust": map[string]any{"enabled": false}},
		"mcpServers": map[string]any{
			"yari": map[string]any{"httpUrl": s.MCPURL, "headers": map[string]string{"Authorization": "Bearer $YARI_MCP_TOKEN", s.MCPHeader: s.ID}},
		},
	})
	if err != nil {
		return err
	}
	l.Files[path.Join(s.Home, ".gemini/settings.json")] = settings
	l.Argv = append(l.Argv, "--model", s.Model)
	if s.Prompt != "" {
		l.Argv = append(l.Argv, "--prompt-interactive", s.Prompt)
	}
	return nil
}

// Secrets returns the secret values in a launch, for redaction.
func (s Session) Secrets() []string {
	var out []string
	for _, v := range []string{s.LLMKey, s.MCPToken} {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

// SortedFiles returns the launch files in a stable order.
func (l Launch) SortedFiles() []string {
	out := make([]string, 0, len(l.Files))
	for p := range l.Files {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
