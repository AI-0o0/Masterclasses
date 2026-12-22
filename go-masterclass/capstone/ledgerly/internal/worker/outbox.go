package worker

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"example.com/ledgerly/internal/repository/postgres"
	"github.com/nats-io/nats.go"
)

type Outbox struct {
	Store     *postgres.Store
	JetStream nats.JetStreamContext
	Logger    *slog.Logger
}

func (o *Outbox) Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := o.publishBatch(ctx); err != nil {
			o.Logger.ErrorContext(ctx, "outbox batch failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
func (o *Outbox) publishBatch(ctx context.Context) error {
	events, err := o.Store.PendingOutbox(ctx, 50)
	if err != nil {
		return err
	}
	for _, event := range events {
		subject := "ledgerly.events." + strings.ReplaceAll(event.Type, ".", "_")
		message := &nats.Msg{Subject: subject, Data: event.Payload, Header: nats.Header{"Nats-Msg-Id": []string{event.ID}}}
		if _, err := o.JetStream.PublishMsg(message); err != nil {
			_ = o.Store.MarkPublishError(ctx, event.ID, err)
			continue
		}
		if err := o.Store.MarkPublished(ctx, event.ID); err != nil {
			return err
		}
	}
	return nil
}
