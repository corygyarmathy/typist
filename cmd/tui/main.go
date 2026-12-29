// the TUI client: (env vars, call, print)
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
)

func main() {
	if err := run(); err != nil {
		slog.Error("client exited with error", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	baseURL := getDefault("TYPIST_API_URL", "http://localhost:8080")
	store, err := NewTokenStore()
	if err != nil {
		return fmt.Errorf("creating new TokenStore: %w", err)
	}

	token, err := store.LoadLive(time.Now())
	if err != nil {
		return fmt.Errorf("getting valid token: %w", err)
	}

	client := NewClient(baseURL, token.Token)

	p := tea.NewProgram(newRoot(ctx, client, store))
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("running tea app: %w", err)
	}

	return nil
}

func getDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
