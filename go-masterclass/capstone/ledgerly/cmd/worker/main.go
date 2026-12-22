package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/ledgerly/internal/config"
	"example.com/ledgerly/internal/platform/cryptobox"
	"example.com/ledgerly/internal/platform/database"
	"example.com/ledgerly/internal/repository/postgres"
	"example.com/ledgerly/internal/worker"
	"github.com/nats-io/nats.go"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("configuration rejected", "error", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		logger.Error("database unavailable", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := database.Migrate(context.Background(), pool); err != nil {
		logger.Error("database migration failed", "error", err)
		os.Exit(1)
	}
	broker, err := nats.Connect(cfg.NATSURL, nats.Name("ledgerly-worker"), nats.RetryOnFailedConnect(true), nats.MaxReconnects(-1), nats.ReconnectWait(time.Second))
	if err != nil {
		logger.Error("broker unavailable", "error", err)
		os.Exit(1)
	}
	defer broker.Close()
	js, err := broker.JetStream()
	if err != nil {
		logger.Error("JetStream unavailable", "error", err)
		os.Exit(1)
	}
	stream := &nats.StreamConfig{Name: "LEDGERLY_EVENTS", Subjects: []string{"ledgerly.events.>"}, Storage: nats.FileStorage, Retention: nats.LimitsPolicy, Duplicates: 2 * time.Minute}
	if _, err = js.StreamInfo(stream.Name); errors.Is(err, nats.ErrStreamNotFound) {
		_, err = js.AddStream(stream)
	} else if err == nil {
		_, err = js.UpdateStream(stream)
	}
	if err != nil {
		logger.Error("JetStream stream setup failed", "error", err)
		os.Exit(1)
	}
	box, err := cryptobox.New([]byte(cfg.WebhookKey))
	if err != nil {
		logger.Error("webhook key rejected", "error", err)
		os.Exit(1)
	}
	store := postgres.New(pool)
	root, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	groupCtx, groupCancel := context.WithCancel(root)
	defer groupCancel()
	go func() {
		if err := (&worker.Outbox{Store: store, JetStream: js, Logger: logger}).Run(groupCtx); err != nil && groupCtx.Err() == nil {
			logger.Error("outbox worker stopped", "error", err)
			groupCancel()
		}
	}()
	go func() {
		if err := (&worker.Webhooks{Store: store, Box: box}).Run(groupCtx); err != nil && groupCtx.Err() == nil {
			logger.Error("webhook worker stopped", "error", err)
			groupCancel()
		}
	}()
	go func() {
		if err := (&worker.Reconciler{Store: store, Logger: logger, Interval: 24 * time.Hour}).Run(groupCtx); err != nil && groupCtx.Err() == nil {
			logger.Error("reconciler stopped", "error", err)
			groupCancel()
		}
	}()
	<-groupCtx.Done()
	logger.Info("Ledgerly worker stopped")
}
