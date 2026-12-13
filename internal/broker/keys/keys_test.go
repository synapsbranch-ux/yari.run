package keys

import (
	"bytes"
	"context"
	"crypto/rand"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func key(t *testing.T) []byte {
	k := make([]byte, 32)
	_, err := rand.Read(k)
	require.NoError(t, err)
	return k
}

func TestSealOpenRoundTripAndBinding(t *testing.T) {
	k := key(t)
	aad := []byte("connection:1|org:a")
	ct, err := Seal(k, []byte("railway-token"), aad)
	require.NoError(t, err)
	require.False(t, bytes.Contains(ct, []byte("railway-token")))

	pt, err := Open(k, ct, aad)
	require.NoError(t, err)
	require.Equal(t, "railway-token", string(pt))

	_, err = Open(k, ct, []byte("connection:2|org:a"))
	require.ErrorIs(t, err, ErrDecrypt, "moved to another row")
	_, err = Open(key(t), ct, aad)
	require.ErrorIs(t, err, ErrDecrypt, "wrong key")
	ct[len(ct)-1] ^= 1
	_, err = Open(k, ct, aad)
	require.ErrorIs(t, err, ErrDecrypt, "modified")
	_, err = Open(k, []byte("short"), aad)
	require.ErrorIs(t, err, ErrDecrypt)
	_, err = Seal([]byte("too short"), []byte("x"), nil)
	require.Error(t, err)
}

func TestSealUsesAFreshNonce(t *testing.T) {
	k := key(t)
	a, _ := Seal(k, []byte("same"), nil)
	b, _ := Seal(k, []byte("same"), nil)
	require.NotEqual(t, a, b)
}

// TestOpenBaoEnvelope runs against a real OpenBao Transit engine. Start one with:
//
//	docker run -d -p 127.0.0.1:8200:8200 -e BAO_DEV_ROOT_TOKEN_ID=dev-only-root \
//	  openbao/openbao:2.7.3 server -dev -dev-listen-address=0.0.0.0:8200
//
// then set YARI_TEST_OPENBAO_ADDR=http://127.0.0.1:8200 and YARI_TEST_OPENBAO_TOKEN=dev-only-root.
// The test enables Transit and creates its key when missing.
func TestOpenBaoEnvelope(t *testing.T) {
	addr, token := os.Getenv("YARI_TEST_OPENBAO_ADDR"), os.Getenv("YARI_TEST_OPENBAO_TOKEN")
	if addr == "" || token == "" {
		t.Skip("YARI_TEST_OPENBAO_ADDR and YARI_TEST_OPENBAO_TOKEN are not set")
	}
	ctx := context.Background()
	require.NoError(t, EnsureTransitKey(ctx, addr, token, "transit", "yari-test"))

	w, err := NewOpenBao(addr, "transit", "yari-test", token)
	require.NoError(t, err)
	env := Envelope{W: w}
	aad := []byte("connection:42|org:7|provider:railway")

	s, err := env.Seal(ctx, []byte("rw-secret-value"), aad)
	require.NoError(t, err)
	require.Equal(t, "openbao:transit/yari-test", s.KeyRef)
	require.True(t, bytes.HasPrefix(s.WrappedDataKey, []byte("vault:v")), "wrapped by Transit")
	require.False(t, bytes.Contains(s.Ciphertext, []byte("rw-secret-value")))

	pt, err := env.Open(ctx, s, aad)
	require.NoError(t, err)
	require.Equal(t, "rw-secret-value", string(pt))

	_, err = env.Open(ctx, s, []byte("connection:43|org:7|provider:railway"))
	require.ErrorIs(t, err, ErrDecrypt)

	bad := s
	bad.WrappedDataKey = []byte("vault:v1:AAAA")
	_, err = env.Open(ctx, bad, aad)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "rw-secret-value")

	other, err := NewOpenBao(addr, "transit", "yari-test", "wrong-token")
	require.NoError(t, err)
	_, err = Envelope{W: other}.Open(ctx, s, aad)
	require.ErrorContains(t, err, "HTTP 403")
}
