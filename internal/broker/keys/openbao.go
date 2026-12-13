package keys

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OpenBao is a Wrapper backed by an OpenBao (or Vault-compatible) Transit secrets engine.
// The key encryption key never leaves OpenBao: data keys are generated there and unwrapped
// there.
type OpenBao struct {
	addr  string // for example https://bao.internal:8200
	mount string // Transit mount path, for example "transit"
	key   string // Transit key name
	token string
	http  *http.Client
}

// NewOpenBao returns a Transit wrapper. token is the broker's OpenBao token, which needs only
// the Transit "datakey/plaintext", "decrypt" and "rewrap" capabilities on this key.
func NewOpenBao(addr, mount, key, token string) (*OpenBao, error) {
	u, err := url.Parse(addr)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("keys: invalid OpenBao address %q", addr)
	}
	if mount == "" || key == "" || token == "" {
		return nil, fmt.Errorf("keys: OpenBao mount, key and token are required")
	}
	return &OpenBao{
		addr:  strings.TrimRight(addr, "/"),
		mount: strings.Trim(mount, "/"),
		key:   key,
		token: token,
		http:  &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// Ref implements Wrapper.
func (o *OpenBao) Ref() string { return "openbao:" + o.mount + "/" + o.key }

// GenerateDataKey implements Wrapper.
func (o *OpenBao) GenerateDataKey(ctx context.Context) (*DataKey, error) {
	var out struct {
		Data struct {
			Plaintext  string `json:"plaintext"`
			Ciphertext string `json:"ciphertext"`
		} `json:"data"`
	}
	if err := o.call(ctx, "datakey/plaintext/"+url.PathEscape(o.key), map[string]any{"bits": 256}, &out); err != nil {
		return nil, err
	}
	pt, err := base64.StdEncoding.DecodeString(out.Data.Plaintext)
	if err != nil || len(pt) != 32 {
		return nil, fmt.Errorf("keys: OpenBao returned an invalid data key")
	}
	return &DataKey{Plaintext: pt, Wrapped: []byte(out.Data.Ciphertext), KeyRef: o.Ref()}, nil
}

// Unwrap implements Wrapper.
func (o *OpenBao) Unwrap(ctx context.Context, wrapped []byte, keyRef string) ([]byte, error) {
	if keyRef != o.Ref() {
		return nil, fmt.Errorf("keys: wrapped with %q, not %q", keyRef, o.Ref())
	}
	var out struct {
		Data struct {
			Plaintext string `json:"plaintext"`
		} `json:"data"`
	}
	if err := o.call(ctx, "decrypt/"+url.PathEscape(o.key), map[string]any{"ciphertext": string(wrapped)}, &out); err != nil {
		return nil, err
	}
	pt, err := base64.StdEncoding.DecodeString(out.Data.Plaintext)
	if err != nil || len(pt) != 32 {
		return nil, fmt.Errorf("keys: OpenBao returned an invalid data key")
	}
	return pt, nil
}

// Rewrap re-encrypts a wrapped data key under the newest version of the key encryption key. The
// data key itself never leaves OpenBao, so the Connection ciphertext stays valid as it is.
func (o *OpenBao) Rewrap(ctx context.Context, wrapped []byte) ([]byte, error) {
	var out struct {
		Data struct {
			Ciphertext string `json:"ciphertext"`
		} `json:"data"`
	}
	if err := o.call(ctx, "rewrap/"+url.PathEscape(o.key), map[string]any{"ciphertext": string(wrapped)}, &out); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(out.Data.Ciphertext, "vault:v") {
		return nil, fmt.Errorf("keys: OpenBao returned an invalid wrapped key")
	}
	return []byte(out.Data.Ciphertext), nil
}

// call posts to the Transit mount. Errors never include the request or response body, which
// may hold key material.
func (o *OpenBao) call(ctx context.Context, path string, body any, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.addr+"/v1/"+o.mount+"/"+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("X-Vault-Token", o.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.http.Do(req)
	if err != nil {
		return fmt.Errorf("keys: OpenBao %s: %w", path, redactErr(err))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("keys: OpenBao %s: read: %w", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("keys: OpenBao %s: HTTP %d", path, resp.StatusCode)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("keys: OpenBao %s: decode response", path)
	}
	return nil
}

// redactErr keeps the error kind but drops URLs that could carry parameters.
func redactErr(err error) error {
	var ue *url.Error
	if e, ok := err.(*url.Error); ok {
		ue = e
		return fmt.Errorf("%s: %w", ue.Op, ue.Err)
	}
	return err
}
