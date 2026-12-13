package keys

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Only the broker may link the key code (threat model section 7). The API, the worker, the MCP
// server and the CLI must not, even indirectly. No service binary links the in-memory test
// provider either: plans apply only through real adapters.
func TestOnlyTheBrokerLinksKeyCode(t *testing.T) {
	const mod = "github.com/synapsbranch-ux/yari.run/"
	brokerOnly := []string{"internal/broker/keys", "internal/broker/store", "internal/broker/server"}
	testOnly := []string{"internal/provider/fake"}
	deps := func(cmd string) string {
		out, err := exec.Command("go", "list", "-deps", "../../../cmd/"+cmd).CombinedOutput()
		require.NoError(t, err, string(out))
		return string(out)
	}
	for _, cmd := range []string{"api", "worker", "mcp", "yari", "migrate"} {
		out := deps(cmd)
		for _, pkg := range append(brokerOnly, testOnly...) {
			require.False(t, strings.Contains(out, mod+pkg+"\n"), "cmd/%s must not link %s", cmd, pkg)
		}
	}
	out := deps("broker")
	for _, pkg := range testOnly {
		require.False(t, strings.Contains(out, mod+pkg+"\n"), "cmd/broker must not link %s", pkg)
	}
}
