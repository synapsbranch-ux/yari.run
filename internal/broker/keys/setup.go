package keys

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// EnsureTransitKey enables the Transit engine at mount and creates an aes256-gcm96 key named key
// when they do not exist yet. It needs an OpenBao token allowed to manage mounts and keys, so it
// is used by `broker setup` and by tests, never by the running broker.
func EnsureTransitKey(ctx context.Context, addr, token, mount, key string) error {
	addr = strings.TrimRight(addr, "/")
	c := &http.Client{Timeout: 10 * time.Second}
	do := func(method, path, body string, ok ...int) error {
		req, err := http.NewRequestWithContext(ctx, method, addr+"/v1/"+path, bytes.NewBufferString(body))
		if err != nil {
			return err
		}
		req.Header.Set("X-Vault-Token", token)
		resp, err := c.Do(req)
		if err != nil {
			return fmt.Errorf("keys: OpenBao %s: %w", path, redactErr(err))
		}
		resp.Body.Close()
		for _, code := range ok {
			if resp.StatusCode == code {
				return nil
			}
		}
		return fmt.Errorf("keys: OpenBao %s %s: HTTP %d", method, path, resp.StatusCode)
	}
	if err := do(http.MethodGet, "sys/mounts/"+mount, "", 200); err != nil {
		if err := do(http.MethodPost, "sys/mounts/"+mount, `{"type":"transit"}`, 200, 204); err != nil {
			return err
		}
	}
	if err := do(http.MethodGet, mount+"/keys/"+key, "", 200); err != nil {
		return do(http.MethodPost, mount+"/keys/"+key, `{"type":"aes256-gcm96"}`, 200, 204)
	}
	return nil
}
