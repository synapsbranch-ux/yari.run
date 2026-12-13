// Command broker is the credential broker: the only process that can decrypt a Connection. It
// listens on the private network only. See docs/threat-model-broker.md.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/synapsbranch-ux/yari.run/internal/broker/keys"
	"github.com/synapsbranch-ux/yari.run/internal/broker/server"
	"github.com/synapsbranch-ux/yari.run/internal/broker/store"
	"github.com/synapsbranch-ux/yari.run/internal/db"
)

func main() {
	if err := run(); err != nil {
		slog.Error("broker stopped", "error", err)
		os.Exit(1)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func required(keys ...string) error {
	var missing []string
	for _, k := range keys {
		if os.Getenv(k) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %v", missing)
	}
	return nil
}

func run() error {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "setup":
			return setup()
		case "rewrap":
			return rewrap()
		default:
			return fmt.Errorf("unknown command %q: use no argument to serve, or setup, or rewrap", os.Args[1])
		}
	}
	if err := required("YARI_BROKER_DATABASE_URL", "YARI_BROKER_OPENBAO_ADDR", "YARI_BROKER_OPENBAO_TOKEN",
		"YARI_BROKER_API_TOKEN", "YARI_BROKER_WORKER_TOKEN"); err != nil {
		return err
	}
	apiToken, workerToken := os.Getenv("YARI_BROKER_API_TOKEN"), os.Getenv("YARI_BROKER_WORKER_TOKEN")
	if apiToken == workerToken {
		return errors.New("YARI_BROKER_API_TOKEN and YARI_BROKER_WORKER_TOKEN must differ: leases are bound to the calling service")
	}
	if len(apiToken) < 32 || len(workerToken) < 32 {
		return errors.New("broker service tokens must be at least 32 characters")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	pool, err := db.NewPool(ctx, os.Getenv("YARI_BROKER_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()

	wrapper, err := keys.NewOpenBao(os.Getenv("YARI_BROKER_OPENBAO_ADDR"), env("YARI_BROKER_TRANSIT_MOUNT", "transit"),
		env("YARI_BROKER_TRANSIT_KEY", "yari-connections"), os.Getenv("YARI_BROKER_OPENBAO_TOKEN"))
	if err != nil {
		return err
	}
	st := &store.Store{Pool: pool, Envelope: &keys.Envelope{W: wrapper}}
	srv := server.New(st, map[string]string{apiToken: server.CallerAPI, workerToken: server.CallerWorker}, log)

	httpSrv := &http.Server{
		Addr:              env("YARI_BROKER_ADDR", ":8095"),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- httpSrv.ListenAndServe() }()
	log.Info("broker listening", "addr", httpSrv.Addr, "key", wrapper.Ref())

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return httpSrv.Shutdown(shutdown)
}

// setup enables Transit and creates the key encryption key if they do not exist yet. It needs an
// OpenBao token with rights to mount engines and create keys, which the running broker never has
// in production.
func setup() error {
	if err := required("YARI_BROKER_OPENBAO_ADDR", "YARI_BROKER_OPENBAO_TOKEN"); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	mount, key := env("YARI_BROKER_TRANSIT_MOUNT", "transit"), env("YARI_BROKER_TRANSIT_KEY", "yari-connections")
	if err := keys.EnsureTransitKey(ctx, os.Getenv("YARI_BROKER_OPENBAO_ADDR"), os.Getenv("YARI_BROKER_OPENBAO_TOKEN"), mount, key); err != nil {
		return err
	}
	slog.Info("transit key ready", "mount", mount, "key", key)
	return nil
}

// rewrap moves every wrapped data key to the newest version of the Transit key. Run it after
// rotating the key; it is safe to run at any time and never decrypts a secret.
func rewrap() error {
	if err := required("YARI_BROKER_DATABASE_URL", "YARI_BROKER_OPENBAO_ADDR", "YARI_BROKER_OPENBAO_TOKEN"); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	pool, err := db.NewPool(ctx, os.Getenv("YARI_BROKER_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	w, err := keys.NewOpenBao(os.Getenv("YARI_BROKER_OPENBAO_ADDR"), env("YARI_BROKER_TRANSIT_MOUNT", "transit"),
		env("YARI_BROKER_TRANSIT_KEY", "yari-connections"), os.Getenv("YARI_BROKER_OPENBAO_TOKEN"))
	if err != nil {
		return err
	}
	res, err := (&store.Store{Pool: pool, Envelope: &keys.Envelope{W: w}}).RewrapAll(ctx, w)
	if err != nil {
		return err
	}
	slog.Info("rewrap done", "rewrapped", res.Rewrapped, "skipped_other_key", res.Skipped)
	return nil
}
