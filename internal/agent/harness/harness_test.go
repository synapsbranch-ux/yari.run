package harness

import (
	"encoding/json"
	"path"
	"slices"
	"strings"
	"testing"
)

func session() Session {
	return Session{
		ID: "11111111-2222-3333-4444-555555555555", Model: "claude-sonnet",
		LLMBaseURL: "http://litellm:4000", LLMKey: "sk-session-secret",
		MCPURL: "http://api:8080/mcp", MCPToken: "yat_session_secret", MCPHeader: "X-Yari-Session",
		Prompt: "Add a Postgres database", Rules: "Never apply without a plan.",
		Home: "/workspace/home", ProjectDir: "/workspace/project",
	}
}

// Secrets go to the harness process environment only: no configuration file holds them.
func TestSecretsStayOutOfFiles(t *testing.T) {
	s := session()
	for _, h := range BuiltIns() {
		l, err := h.Launch(s)
		if err != nil {
			t.Fatalf("%s: %v", h.ID, err)
		}
		for p, b := range l.Files {
			for _, secret := range s.Secrets() {
				if strings.Contains(string(b), secret) {
					t.Errorf("%s: %s contains a session secret", h.ID, p)
				}
			}
		}
		for _, a := range l.Argv {
			for _, secret := range s.Secrets() {
				if strings.Contains(a, secret) {
					t.Errorf("%s: argv contains a session secret", h.ID)
				}
			}
		}
		if l.Env["YARI_LLM_KEY"] != s.LLMKey || l.Env["YARI_MCP_TOKEN"] != s.MCPToken {
			t.Errorf("%s: session secrets missing from the environment", h.ID)
		}
		if l.Env["HOME"] != s.Home {
			t.Errorf("%s: HOME = %q", h.ID, l.Env["HOME"])
		}
	}
}

func TestBuiltInLaunches(t *testing.T) {
	s := session()
	cases := map[string]struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{
		OpenCode: {
			argv:  []string{"opencode", s.ProjectDir, "--prompt", s.Prompt},
			rules: ".config/opencode/AGENTS.md",
			env:   map[string]string{"OPENAI_BASE_URL": "http://litellm:4000/v1"},
			files: []string{".config/opencode/opencode.json"},
		},
		ClaudeCode: {
			argv:  []string{"claude", s.Prompt, "--mcp-config", "/workspace/home/.yari/claude-mcp.json"},
			rules: ".claude/CLAUDE.md",
			env:   map[string]string{"ANTHROPIC_BASE_URL": "http://litellm:4000", "ANTHROPIC_AUTH_TOKEN": s.LLMKey, "ANTHROPIC_MODEL": s.Model},
			files: []string{".claude.json", ".yari/claude-mcp.json"},
		},
		Codex: {
			argv:  []string{"codex", s.Prompt},
			rules: ".codex/AGENTS.md",
			files: []string{".codex/config.toml"},
		},
		GeminiCLI: {
			argv:  []string{"gemini", "--model", s.Model, "--prompt-interactive", s.Prompt},
			rules: ".gemini/GEMINI.md",
			env:   map[string]string{"GOOGLE_GEMINI_BASE_URL": "http://litellm:4000", "GEMINI_API_KEY": s.LLMKey},
			files: []string{".gemini/settings.json"},
		},
	}
	cases[Grok] = struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{argv: []string{"grok", s.Prompt}, rules: ".grok/AGENTS.md", files: []string{".grok/config.toml"}}
	cases[Copilot] = struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{
		argv: []string{"copilot", "--interactive", s.Prompt}, rules: ".copilot/copilot-instructions.md",
		env:   map[string]string{"COPILOT_OFFLINE": "true", "COPILOT_PROVIDER_BASE_URL": "http://litellm:4000/v1", "COPILOT_PROVIDER_API_KEY": s.LLMKey, "COPILOT_MODEL": s.Model},
		files: []string{".copilot/config.json", ".copilot/mcp-config.json"},
	}
	cases[CodeBuddy] = struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{
		argv: []string{"codebuddy", s.Prompt, "--mcp-config", "/workspace/home/.yari/codebuddy-mcp.json"}, rules: ".codebuddy/CODEBUDDY.md",
		env:   map[string]string{"CODEBUDDY_BASE_URL": "http://litellm:4000/v1", "CODEBUDDY_API_KEY": s.LLMKey, "CODEBUDDY_MODEL": s.Model},
		files: []string{".yari/codebuddy-mcp.json"},
	}
	cases[QwenCode] = struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{
		argv: []string{"qwen", "--prompt-interactive", s.Prompt}, rules: ".qwen/QWEN.md",
		env:   map[string]string{"OPENAI_BASE_URL": "http://litellm:4000/v1", "OPENAI_API_KEY": s.LLMKey, "OPENAI_MODEL": s.Model},
		files: []string{".qwen/settings.json"},
	}
	cases[Kilo] = struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{argv: []string{"kilo", s.ProjectDir, "--prompt", s.Prompt}, rules: ".config/kilo/AGENTS.md", files: []string{".config/kilo/kilo.json"}}
	cases[Vibe] = struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{argv: []string{"vibe", "--trust", "--", s.Prompt}, rules: ".vibe/AGENTS.md", files: []string{".vibe/config.toml"}}
	cases[OpenHands] = struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{
		argv: []string{"openhands", "--override-with-envs", "--task", s.Prompt}, rules: ".openhands/skills/yari.md",
		env:   map[string]string{"LLM_BASE_URL": "http://litellm:4000/v1", "LLM_API_KEY": s.LLMKey, "LLM_MODEL": "openai/" + s.Model},
		files: []string{".openhands/mcp.json"},
	}
	// Kimi Code and Crush take no first instruction: the prompt is left out.
	cases[KimiCode] = struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{argv: []string{"kimi"}, rules: ".kimi-code/AGENTS.md", files: []string{".kimi-code/config.toml", ".kimi-code/mcp.json"}}
	cases[Crush] = struct {
		argv  []string
		rules string
		env   map[string]string
		files []string
	}{argv: []string{"crush"}, rules: ".yari/AGENTS.md", files: []string{".config/crush/crush.json"}}
	if len(cases) != len(BuiltIns()) {
		t.Fatalf("%d cases for %d built-in harnesses", len(cases), len(BuiltIns()))
	}
	for id, want := range cases {
		h, ok := BuiltIn(id)
		if !ok {
			t.Fatalf("%s is not built in", id)
		}
		l, err := h.Launch(s)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if !slices.Equal(l.Argv, want.argv) {
			t.Errorf("%s: argv = %q, want %q", id, l.Argv, want.argv)
		}
		if got := string(l.Files[path.Join(s.Home, want.rules)]); got != s.Rules {
			t.Errorf("%s: rules file %s = %q", id, want.rules, got)
		}
		for k, v := range want.env {
			if l.Env[k] != v {
				t.Errorf("%s: %s = %q, want %q", id, k, l.Env[k], v)
			}
		}
		for _, f := range want.files {
			b, ok := l.Files[path.Join(s.Home, f)]
			if !ok {
				t.Errorf("%s: %s not written", id, f)
			} else if strings.HasSuffix(f, ".json") && !json.Valid(b) {
				t.Errorf("%s: %s is not valid JSON", id, f)
			}
		}
	}
}

func TestPromptIsOptional(t *testing.T) {
	s := session()
	s.Prompt = ""
	for _, h := range BuiltIns() {
		l, err := h.Launch(s)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range l.Argv {
			if a == "" || a == "--" || a == "--prompt" || a == "--prompt-interactive" || a == "--task" {
				t.Errorf("%s: argv %q passes an empty prompt", h.ID, l.Argv)
			}
		}
	}
}

func TestOrganizationHarness(t *testing.T) {
	s := session()
	h := Harness{ID: "0d9c3f0e-1c5a-4b1e-9d55-0f1d2a3b4c5d", Name: "Aider", Image: "ghcr.io/acme/aider:1",
		Command: []string{"aider", "--no-git"}, Protocol: ProtocolOpenAI}
	l, err := h.Launch(s)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(l.Argv, h.Command) {
		t.Errorf("argv = %q", l.Argv)
	}
	if l.Env["OPENAI_BASE_URL"] != "http://litellm:4000/v1" || l.Env["OPENAI_API_KEY"] != s.LLMKey {
		t.Errorf("OpenAI variables not set: %v", l.Env)
	}
	if l.Env["YARI_PROMPT"] != s.Prompt || l.Env["YARI_MODEL"] != s.Model {
		t.Errorf("YARI_PROMPT or YARI_MODEL not set")
	}
	rules := path.Join(s.Home, ".yari/AGENTS.md")
	if l.Env["YARI_RULES_FILE"] != rules || string(l.Files[rules]) != s.Rules {
		t.Errorf("rules not at %s", rules)
	}
	if len(l.Files) != 1 {
		t.Errorf("an organization harness gets only the rules file, got %v", l.SortedFiles())
	}

	h.Protocol = "smoke-signals"
	if _, err := h.Launch(s); err == nil {
		t.Error("unknown protocol accepted")
	}
	h.Protocol, h.Command = ProtocolOpenAI, nil
	if _, err := h.Launch(s); err == nil {
		t.Error("empty command accepted")
	}
}
