package sandbox

import (
	"fmt"
	"regexp"
	"strings"
)

// SandboxKeyEnv is the exact name of the environment variable the terminal server in the sandbox
// (cmd/yari-term) reads its key from. It is the only secret allowed in a Sandbox environment, and
// yari-term removes it from its own environment before it starts the harness.
const SandboxKeyEnv = "YARI_SANDBOX_KEY"

// SessionKeyPrefix starts every sandbox key that yari.run generates, so a real key can never be
// mistaken for one.
const SessionKeyPrefix = "ysk_"

// forbiddenNameParts are name fragments that mark a credential. Matched case-insensitively.
var forbiddenNameParts = []string{
	"ANTHROPIC", "OPENAI", "AWS_", "DATABASE_URL", "MASTER_KEY", "PASSWORD",
	"SECRET", "TOKEN", "API_KEY", "APIKEY", "PRIVATE_KEY", "CREDENTIAL", "LITELLM",
}

// forbiddenValue matches values that look like long-lived credentials.
var forbiddenValue = regexp.MustCompile(`(?i)^(sk-[a-z0-9_-]{8,}|sk-ant-|AKIA[0-9A-Z]{8,}|ASIA[0-9A-Z]{8,}|ghp_|gho_|ghs_|github_pat_|glpat-|xox[abprs]-|AIza[0-9A-Za-z_-]{8,}|yari_|eyJ[a-z0-9_-]{8,}\.|-----BEGIN |postgres(ql)?://[^/\s]*@|mysql://[^/\s]*@|mongodb(\+srv)?://[^/\s]*@|redis://[^/\s]*@)`)

// ValidateEnv rejects any variable that looks like a long-lived credential. The only secret
// allowed is the sandbox key, under exactly SandboxKeyEnv, and its value must carry
// SessionKeyPrefix. The LiteLLM virtual key and the yari session token are sent to the terminal
// server when the harness starts, never as container environment.
func ValidateEnv(env map[string]string) error {
	for name, value := range env {
		if name == "" || strings.ContainsAny(name, "= \t\n") {
			return fmt.Errorf("sandbox: invalid environment variable name %q", name)
		}
		if name == SandboxKeyEnv {
			if !strings.HasPrefix(value, SessionKeyPrefix) || len(value) < len(SessionKeyPrefix)+16 {
				return fmt.Errorf("sandbox: %s must be a generated sandbox key (prefix %s)", SandboxKeyEnv, SessionKeyPrefix)
			}
			continue
		}
		upper := strings.ToUpper(name)
		for _, bad := range forbiddenNameParts {
			if strings.Contains(upper, bad) {
				return fmt.Errorf("sandbox: environment variable %s looks like a credential and is not allowed in a sandbox", name)
			}
		}
		if forbiddenValue.MatchString(strings.TrimSpace(value)) {
			return fmt.Errorf("sandbox: the value of environment variable %s looks like a credential and is not allowed in a sandbox", name)
		}
	}
	return nil
}
