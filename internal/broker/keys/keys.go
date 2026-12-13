// Package keys implements envelope encryption for the credential broker.
//
// Each Connection secret is sealed with its own 256-bit data key (AES-256-GCM). The data key is
// generated and wrapped by a key encryption key that never leaves the key service (OpenBao
// Transit, or AWS KMS once it is configured). Only the wrapped data key is stored next to the
// ciphertext. Associated data binds a ciphertext to the row it belongs to, so a ciphertext copied
// to another Connection or Organization fails to open.
//
// This package is imported only by the broker. The API and the worker must not link it
// (see internal/broker/deps_test.go).
package keys

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

// DataKey is a freshly generated data key: the plaintext for immediate use and the wrapped form
// to store. Callers must call Wipe once the plaintext is no longer needed.
type DataKey struct {
	Plaintext []byte
	Wrapped   []byte
	// KeyRef names the key encryption key, for example "openbao:transit/yari-connections".
	KeyRef string
}

// Wipe overwrites the plaintext key. Go cannot guarantee no copy survives, but this keeps the
// window small (threat model I4).
func (d *DataKey) Wipe() { wipe(d.Plaintext) }

// Rewrapper is a Wrapper that can move a wrapped data key to the newest key version without
// exposing it. Used by the rewrap job after the key encryption key rotates.
type Rewrapper interface {
	Wrapper
	Rewrap(ctx context.Context, wrapped []byte) ([]byte, error)
}

// Wrapper is a key encryption key held by a key service.
type Wrapper interface {
	// GenerateDataKey returns a new 256-bit data key, plaintext and wrapped.
	GenerateDataKey(ctx context.Context) (*DataKey, error)
	// Unwrap returns the plaintext of a wrapped data key. keyRef must match the wrapper.
	Unwrap(ctx context.Context, wrapped []byte, keyRef string) ([]byte, error)
	// Ref names the key encryption key, stored with each ciphertext.
	Ref() string
}

// ErrDecrypt is returned when a ciphertext does not open: wrong key, wrong associated data or
// a modified row. It never says which, so it leaks nothing about the secret.
var ErrDecrypt = errors.New("keys: ciphertext does not open")

const nonceSize = 12

// Seal encrypts plaintext with a 32-byte data key. The output is nonce || ciphertext || tag.
func Seal(dataKey, plaintext, aad []byte) ([]byte, error) {
	gcm, err := newGCM(dataKey)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, nonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("keys: nonce: %w", err)
	}
	return gcm.Seal(nonce, nonce, plaintext, aad), nil
}

// Open decrypts the output of Seal. Any mismatch returns ErrDecrypt.
func Open(dataKey, sealed, aad []byte) ([]byte, error) {
	gcm, err := newGCM(dataKey)
	if err != nil {
		return nil, err
	}
	if len(sealed) < nonceSize+gcm.Overhead() {
		return nil, ErrDecrypt
	}
	out, err := gcm.Open(nil, sealed[:nonceSize], sealed[nonceSize:], aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	return out, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("keys: data key must be 32 bytes, got %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// Envelope seals and opens secrets with a fresh data key per secret.
type Envelope struct{ W Wrapper }

// Sealed is what gets stored for one secret.
type Sealed struct {
	Ciphertext     []byte
	WrappedDataKey []byte
	KeyRef         string
}

// Seal encrypts secret under a new data key bound to aad.
func (e Envelope) Seal(ctx context.Context, secret, aad []byte) (Sealed, error) {
	dk, err := e.W.GenerateDataKey(ctx)
	if err != nil {
		return Sealed{}, fmt.Errorf("keys: generate data key: %w", err)
	}
	defer dk.Wipe()
	ct, err := Seal(dk.Plaintext, secret, aad)
	if err != nil {
		return Sealed{}, err
	}
	return Sealed{Ciphertext: ct, WrappedDataKey: dk.Wrapped, KeyRef: dk.KeyRef}, nil
}

// Open decrypts a stored secret. The caller must wipe the result when done.
func (e Envelope) Open(ctx context.Context, s Sealed, aad []byte) ([]byte, error) {
	if s.KeyRef != e.W.Ref() {
		return nil, fmt.Errorf("keys: secret sealed with %q, broker uses %q", s.KeyRef, e.W.Ref())
	}
	key, err := e.W.Unwrap(ctx, s.WrappedDataKey, s.KeyRef)
	if err != nil {
		return nil, fmt.Errorf("keys: unwrap data key: %w", err)
	}
	defer wipe(key)
	return Open(key, s.Ciphertext, aad)
}

// Wipe overwrites a decrypted secret.
func Wipe(b []byte) { wipe(b) }
