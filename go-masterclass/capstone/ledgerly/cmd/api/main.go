package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/ledgerly/internal/auth"
	"example.com/ledgerly/internal/config"
	"example.com/ledgerly/internal/platform/cryptobox"
	"example.com/ledgerly/internal/platform/database"
	"example.com/ledgerly/internal/repository/postgres"
	"example.com/ledgerly/internal/service"
	httpapi "example.com/ledgerly/internal/transport/http"
	"github.com/nats-io/nats.go"
)

type transferAdapter struct{ store *postgres.Store }

func (a transferAdapter) Transfer(ctx context.Context, command service.TransferCommand) (service.TransferResult, bool, error) {
	input := postgres.TransferInput{Principal: command.Principal, FromAccountID: command.FromAccountID, ToAccountID: command.ToAccountID, Currency: command.Money.Currency, AmountMinor: command.Money.Minor, Key: command.Key, RequestID: command.RequestID, Fingerprint: command.Fingerprint}
	transfer, replayed, err := a.store.Transfer(ctx, input)
	if errors.Is(err, postgres.ErrConflict) {
		return service.TransferResult{}, false, service.ErrConflict
	}
	if errors.Is(err, postgres.ErrOverdraft) {
		return service.TransferResult{}, false, service.ErrOverdraft
	}
	if errors.Is(err, postgres.ErrDenied) {
		return service.TransferResult{}, false, service.ErrDenied
	}
	if errors.Is(err, postgres.ErrNotFound) {
		return service.TransferResult{}, false, service.ErrNotFound
	}
	if err != nil {
		return service.TransferResult{}, false, err
	}
	return service.TransferResult{ID: transfer.ID, OrganizationID: transfer.OrganizationID, FromAccountID: transfer.FromAccountID, ToAccountID: transfer.ToAccountID, Currency: transfer.Currency, AmountMinor: transfer.AmountMinor, Status: transfer.Status, CreatedAt: transfer.CreatedAt}, replayed, nil
}

func main() {
	check := flag.Bool("check-ready", false, "check local readiness and exit")
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("configuration rejected", "error", err)
		os.Exit(1)
	}
	if *check {
		client := &http.Client{Timeout: 2 * time.Second}
		response, err := client.Get("http://127.0.0.1" + cfg.HTTPAddr + "/ready")
		if err != nil {
			os.Exit(1)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database unavailable", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool); err != nil {
		logger.Error("database migration failed", "error", err)
		os.Exit(1)
	}
	manager, err := auth.NewManager([]byte(cfg.JWTSecret))
	if err != nil {
		logger.Error("authentication configuration rejected", "error", err)
		os.Exit(1)
	}
	box, err := cryptobox.New([]byte(cfg.WebhookKey))
	if err != nil {
		logger.Error("webhook encryption configuration rejected", "error", err)
		os.Exit(1)
	}
	broker, err := nats.Connect(cfg.NATSURL, nats.Name("ledgerly-api"), nats.RetryOnFailedConnect(true), nats.MaxReconnects(-1), nats.ReconnectWait(time.Second))
	if err != nil {
		logger.Error("broker unavailable", "error", err)
		os.Exit(1)
	}
	defer broker.Close()
	store := postgres.New(pool)
	handler := httpapi.New(store, service.NewTransfers(transferAdapter{store: store}), manager, box, broker, logger)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-signalCtx.Done()
		shutdown, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		if err := server.Shutdown(shutdown); err != nil {
			logger.Error("API shutdown failed", "error", err)
		}
	}()
	logger.Info("Ledgerly API starting", "address", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("API server failed", "error", err)
		os.Exit(1)
	}
}
