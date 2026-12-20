// Command yari-term is the terminal server inside an Agent Session sandbox. It is the container's
// entrypoint: it waits for the worker to start the chosen harness in a PTY and lets people attach
// to that terminal through the API. See internal/term.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/synapsbranch-ux/yari.run/internal/sandbox"
	"github.com/synapsbranch-ux/yari.run/internal/term"
)

func main() {
	addr := flag.String("addr", ":8000", "listen address")
	flag.Parse()

	key := os.Getenv(sandbox.SandboxKeyEnv)
	if key == "" {
		slog.Error("the sandbox key is missing", "env", sandbox.SandboxKeyEnv)
		os.Exit(1)
	}
	// The harness must never see the sandbox key.
	_ = os.Unsetenv(sandbox.SandboxKeyEnv)
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, sandbox.SandboxKeyEnv+"=") {
			env = append(env, kv)
		}
	}
	srv, err := term.New(key, env)
	if err != nil {
		slog.Error("start", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	hs := &http.Server{Addr: *addr, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() {
		slog.Info("yari-term listening", "addr", *addr)
		errc <- hs.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("yari-term stopped", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		srv.Stop(3 * time.Second)
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = hs.Shutdown(shutdown)
	}
}
