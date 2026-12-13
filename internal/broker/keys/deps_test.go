package keys

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Only the broker may link the key code (threat model section 7). The API, the worker, the MCP
// server and the CLI must not, even indirectly.
func TestOnlyTheBrokerLinksKeyCode(t *testing.T) {
	const self = "github.com/synapsbranch-ux/yari.run/internal/broker/keys"
	for _, cmd := range []string{"api", "worker", "mcp", "yari", "migrate"} {
		out, err := exec.Command("go", "list", "-deps", "../../../cmd/"+cmd).CombinedOutput()
		require.NoError(t, err, string(out))
		require.False(t, strings.Contains(string(out), self+"\n"), "cmd/%s must not link %s", cmd, self)
	}
}
