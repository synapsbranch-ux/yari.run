package server

import (
	"bytes"
	"io"
	"net/http"
)

// redactedMarker replaces the credential if a provider echoes it in a response (threat I1).
var redactedMarker = []byte("[redacted]")

// redactor streams a response and replaces every occurrence of secret, also across write
// boundaries: it holds back the last len(secret)-1 bytes until more data or Close.
type redactor struct {
	w      io.Writer
	secret []byte
	buf    []byte
}

func newRedactor(w io.Writer, secret []byte) *redactor {
	return &redactor{w: w, secret: secret}
}

func (r *redactor) Write(p []byte) (int, error) {
	if len(r.secret) == 0 {
		return r.w.Write(p)
	}
	r.buf = append(r.buf, p...)
	r.buf = bytes.ReplaceAll(r.buf, r.secret, redactedMarker)
	keep := len(r.secret) - 1
	if len(r.buf) > keep {
		n := len(r.buf) - keep
		if _, err := r.w.Write(r.buf[:n]); err != nil {
			return 0, err
		}
		r.buf = append(r.buf[:0], r.buf[n:]...)
		if f, ok := r.w.(http.Flusher); ok {
			f.Flush()
		}
	}
	return len(p), nil
}

// Close writes what is held back. It does not close the underlying writer.
func (r *redactor) Close() error {
	if len(r.buf) == 0 {
		return nil
	}
	_, err := r.w.Write(r.buf)
	clear(r.buf)
	r.buf = r.buf[:0]
	return err
}
