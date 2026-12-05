package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/manoharkurukuri/ci-config-server/internal/handler"
	"github.com/manoharkurukuri/ci-config-server/internal/processor"
	"github.com/manoharkurukuri/ci-config-server/internal/security"
)

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	key, err := security.LoadPublicKey(env("PUBLIC_KEY_FILE", "/keys/public-key.pem"))
	if err != nil {
		log.Fatal(err)
	}
	p, err := processor.New(env("LIBSONNETS_PATH", "/libsonnets"), os.Getenv("STEP_DEFAULTS_YAML"))
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: env("LISTEN_ADDR", ":8080"), Handler: handler.New(p, key), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(timeout); err != nil {
			log.Print("shutdown deadline exceeded")
		}
	}()
	log.Printf("config server listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
