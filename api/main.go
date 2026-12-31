// Room Finder API
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/kikudesuyo/room-finder/api/library"
	"github.com/kikudesuyo/room-finder/api/route"
	"github.com/kikudesuyo/room-finder/api/service"
)

func main() {
	os.Exit(run())
}

// minJWTSecretBytes は HS256 の鍵として必要な最小の長さ
const minJWTSecretBytes = 32

// checkJWTSecret は JWT_SECRET が設定されていて 32 バイト以上かを確認する (値は出さない)
func checkJWTSecret(secret string) error {
	if secret == "" {
		return errors.New("JWT_SECRET is not set")
	}
	if len(secret) < minJWTSecretBytes {
		return fmt.Errorf("JWT_SECRET must be at least %d bytes", minJWTSecretBytes)
	}
	return nil
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := checkJWTSecret(library.Env("JWT_SECRET")); err != nil {
		slog.Error(err.Error())
		return 1
	}
	if err := library.InitDB(); err != nil {
		slog.Error("init db failed", "cause", err.Error())
		return 1
	}
	if utf8.RuneCountInString(library.Env("APP_PASSWORD")) < service.MinPasswordRunes {
		slog.Warn("APP_PASSWORD is shorter than 12 characters, nobody can log in")
	}

	port := library.Env("PORT")
	if port == "" {
		port = "8082"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           route.NewRouter(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ln, err := net.Listen("tcp", server.Addr)
	if err != nil {
		slog.Error("listen failed", "cause", err.Error())
		return 1
	}
	errCh := make(chan error, 1)
	go func() { errCh <- server.Serve(ln) }()
	slog.Info("api server is running", "port", port)

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "cause", err.Error())
			return 1
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("shutdown failed", "cause", err.Error())
			return 1
		}
	}
	return 0
}
