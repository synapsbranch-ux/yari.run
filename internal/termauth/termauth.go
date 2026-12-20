// Package termauth derives the per-session sandbox key and signs the short-lived tickets that open
// a session terminal. The API and the worker share one secret (YARI_TERMINAL_SECRET), so neither
// has to store a sandbox key and any API instance can relay any terminal.
package termauth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/synapsbranch-ux/yari.run/internal/sandbox"
)

// MinSecretLen is the shortest secret accepted.
const MinSecretLen = 32

// TicketTTL is how long a terminal ticket can be used.
const TicketTTL = time.Minute

// ErrNoSecret means the terminal secret is not configured.
var ErrNoSecret = errors.New("YARI_TERMINAL_SECRET is not set or shorter than 32 characters")

var b64 = base64.RawURLEncoding

func mac(secret, purpose string, data []byte) []byte {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(purpose))
	h.Write([]byte{0})
	h.Write(data)
	return h.Sum(nil)
}

// CheckSecret returns ErrNoSecret if secret is unusable.
func CheckSecret(secret string) error {
	if len(secret) < MinSecretLen || secret == "change-me" {
		return ErrNoSecret
	}
	return nil
}

// SandboxKey returns the key of the session's terminal server.
func SandboxKey(secret string, session uuid.UUID) (string, error) {
	if err := CheckSecret(secret); err != nil {
		return "", err
	}
	return sandbox.SessionKeyPrefix + b64.EncodeToString(mac(secret, "sandbox-key", session[:])), nil
}

// Ticket lets one person open one session terminal for a minute.
type Ticket struct {
	Organization uuid.UUID `json:"o"`
	Session      uuid.UUID `json:"s"`
	Principal    uuid.UUID `json:"p"`
	Expires      int64     `json:"e"` // unix seconds
	Nonce        string    `json:"n"`
}

// Sign returns the ticket as a URL-safe string.
func Sign(secret string, t Ticket) (string, error) {
	if err := CheckSecret(secret); err != nil {
		return "", err
	}
	payload, err := json.Marshal(t)
	if err != nil {
		return "", err
	}
	return b64.EncodeToString(payload) + "." + b64.EncodeToString(mac(secret, "terminal-ticket", payload)), nil
}

// ErrBadTicket means the ticket is malformed, forged or expired.
var ErrBadTicket = errors.New("the terminal ticket is invalid or expired")

// Verify checks the signature and the expiry.
func Verify(secret, token string, now time.Time) (Ticket, error) {
	if err := CheckSecret(secret); err != nil {
		return Ticket{}, err
	}
	p, s, ok := strings.Cut(token, ".")
	if !ok {
		return Ticket{}, ErrBadTicket
	}
	payload, err := b64.DecodeString(p)
	if err != nil {
		return Ticket{}, ErrBadTicket
	}
	sig, err := b64.DecodeString(s)
	if err != nil || !hmac.Equal(sig, mac(secret, "terminal-ticket", payload)) {
		return Ticket{}, ErrBadTicket
	}
	var t Ticket
	if json.Unmarshal(payload, &t) != nil || now.Unix() > t.Expires {
		return Ticket{}, ErrBadTicket
	}
	return t, nil
}
