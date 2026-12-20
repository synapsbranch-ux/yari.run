package termauth_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/synapsbranch-ux/yari.run/internal/sandbox"
	"github.com/synapsbranch-ux/yari.run/internal/termauth"
)

const secret = "0123456789abcdef0123456789abcdef-test"

func TestSandboxKey(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	ka, err := termauth.SandboxKey(secret, a)
	require.NoError(t, err)
	kb, _ := termauth.SandboxKey(secret, b)
	ka2, _ := termauth.SandboxKey(secret, a)
	other, _ := termauth.SandboxKey(secret+"x", a)
	require.Equal(t, ka, ka2, "stable for a session")
	require.NotEqual(t, ka, kb, "different per session")
	require.NotEqual(t, ka, other, "depends on the secret")
	require.True(t, strings.HasPrefix(ka, sandbox.SessionKeyPrefix))
	require.NoError(t, sandbox.ValidateEnv(map[string]string{sandbox.SandboxKeyEnv: ka}))

	for _, bad := range []string{"", "short", "change-me"} {
		_, err := termauth.SandboxKey(bad, a)
		require.ErrorIs(t, err, termauth.ErrNoSecret)
	}
}

func TestTickets(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	tk := termauth.Ticket{Organization: uuid.New(), Session: uuid.New(), Principal: uuid.New(), Expires: now.Add(termauth.TicketTTL).Unix(), Nonce: "n"}
	s, err := termauth.Sign(secret, tk)
	require.NoError(t, err)

	got, err := termauth.Verify(secret, s, now)
	require.NoError(t, err)
	require.Equal(t, tk, got)

	_, err = termauth.Verify(secret, s, now.Add(2*time.Minute))
	require.ErrorIs(t, err, termauth.ErrBadTicket, "expired")
	_, err = termauth.Verify(secret+"x", s, now)
	require.ErrorIs(t, err, termauth.ErrBadTicket, "other secret")

	payload, sig, _ := strings.Cut(s, ".")
	forged, _ := termauth.Sign(secret+"x", termauth.Ticket{Session: tk.Session, Expires: tk.Expires})
	_, fsig, _ := strings.Cut(forged, ".")
	for _, bad := range []string{"", "x", payload, payload + "." + fsig, payload + ".AAAA", "AAAA." + sig} {
		_, err := termauth.Verify(secret, bad, now)
		require.ErrorIs(t, err, termauth.ErrBadTicket, bad)
	}
}
