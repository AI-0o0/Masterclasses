package worker

import (
	"context"
	"log/slog"
	"time"

	"example.com/ledgerly/internal/repository/postgres"
)

type Reconciler struct {
	Store    *postgres.Store
	Logger   *slog.Logger
	Interval time.Duration
}

func (r *Reconciler) Run(ctx context.Context) error {
	interval := r.Interval
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	if err := r.check(ctx); err != nil {
		r.Logger.ErrorContext(ctx, "initial reconciliation failed", "error", err)
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := r.check(ctx); err != nil {
				r.Logger.ErrorContext(ctx, "reconciliation failed", "error", err)
			}
		}
	}
}
func (r *Reconciler) check(ctx context.Context) error {
	unbalanced, projectionMismatch, err := r.Store.Reconcile(ctx)
	if err != nil {
		return err
	}
	stale, err := r.Store.StaleOutbox(ctx, 15*time.Minute)
	if err != nil {
		return err
	}
	if unbalanced != 0 || projectionMismatch != 0 || stale != 0 {
		r.Logger.ErrorContext(ctx, "ledger reconciliation discrepancy", "unbalanced_transfers", unbalanced, "projection_mismatches", projectionMismatch, "stale_outbox", stale)
		return nil
	}
	r.Logger.InfoContext(ctx, "ledger reconciliation passed")
	return nil
}
