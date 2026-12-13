package server

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/synapsbranch-ux/yari.run/internal/broker/client"
)

func TestRedactorAcrossWriteBoundaries(t *testing.T) {
	secret := []byte("tok-123456")
	input := "a tok-123456 b tok-123456tok-123456 end tok-12345"
	for size := 1; size <= len(input); size++ {
		var out bytes.Buffer
		r := newRedactor(&out, secret)
		for i := 0; i < len(input); i += size {
			_, err := r.Write([]byte(input[i:min(i+size, len(input))]))
			require.NoError(t, err)
		}
		require.NoError(t, r.Close())
		require.Equal(t, "a [redacted] b [redacted][redacted] end tok-12345", out.String(), "chunk size %d", size)
	}
}

func TestAllowlistCoversExactlyTheConnectableProviders(t *testing.T) {
	var got []string
	for p := range AllowedHosts {
		got = append(got, p)
	}
	require.ElementsMatch(t, client.Providers, got)
}
