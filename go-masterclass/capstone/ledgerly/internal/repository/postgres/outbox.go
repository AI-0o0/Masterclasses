package postgres

import (
	"context"
	"fmt"
	"time"
)

type OutboxEvent struct {
	ID             string
	OrganizationID string
	Type           string
	Payload        []byte
	Attempts       int
}

func (s *Store) PendingOutbox(ctx context.Context, limit int) ([]OutboxEvent, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, "SELECT id::text,organization_id::text,event_type,payload,attempts FROM outbox_events WHERE published_at IS NULL AND available_at<=now() ORDER BY created_at,id FOR UPDATE SKIP LOCKED LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	events := make([]OutboxEvent, 0)
	for rows.Next() {
		var event OutboxEvent
		if err := rows.Scan(&event.ID, &event.OrganizationID, &event.Type, &event.Payload, &event.Attempts); err != nil {
			rows.Close()
			return nil, err
		}
		events = append(events, event)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return events, nil
}
func (s *Store) MarkPublished(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, "UPDATE outbox_events SET published_at=now(),last_error=NULL WHERE id=$1 AND published_at IS NULL", id)
	return err
}
func (s *Store) MarkPublishError(ctx context.Context, id string, cause error) error {
	message := cause.Error()
	if len(message) > 500 {
		message = message[:500]
	}
	_, err := s.pool.Exec(ctx, "UPDATE outbox_events SET attempts=attempts+1,last_error=$2,available_at=now()+LEAST(300,power(2,LEAST(attempts,8))) * interval '1 second' WHERE id=$1 AND published_at IS NULL", id, message)
	return err
}

type WebhookDelivery struct {
	EventID         string
	EndpointID      string
	URL             string
	EncryptedSecret []byte
	Payload         []byte
	Attempts        int
}

func (s *Store) DueWebhooks(ctx context.Context, limit int) ([]WebhookDelivery, error) {
	_, err := s.pool.Exec(ctx, "INSERT INTO webhook_deliveries(outbox_id,endpoint_id) SELECT o.id,w.id FROM outbox_events o JOIN webhook_endpoints w ON w.organization_id=o.organization_id AND w.active WHERE o.published_at IS NOT NULL ON CONFLICT DO NOTHING")
	if err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	query := "WITH due AS (SELECT outbox_id,endpoint_id FROM webhook_deliveries WHERE delivered_at IS NULL AND next_attempt_at<=now() AND attempts<8 AND (locked_until IS NULL OR locked_until<now()) ORDER BY next_attempt_at FOR UPDATE SKIP LOCKED LIMIT $1) UPDATE webhook_deliveries d SET locked_until=now()+interval '30 seconds' FROM due JOIN webhook_endpoints w ON w.id=due.endpoint_id JOIN outbox_events o ON o.id=due.outbox_id WHERE d.outbox_id=due.outbox_id AND d.endpoint_id=due.endpoint_id RETURNING d.outbox_id::text,d.endpoint_id::text,w.url,w.encrypted_secret,o.payload,d.attempts"
	rows, err := tx.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]WebhookDelivery, 0)
	for rows.Next() {
		var item WebhookDelivery
		if err := rows.Scan(&item.EventID, &item.EndpointID, &item.URL, &item.EncryptedSecret, &item.Payload, &item.Attempts); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return items, nil
}
func (s *Store) FinishWebhook(ctx context.Context, item WebhookDelivery, status int, deliveryErr error) error {
	if deliveryErr == nil && status >= 200 && status < 300 {
		_, err := s.pool.Exec(ctx, "UPDATE webhook_deliveries SET delivered_at=now(),locked_until=NULL,attempts=attempts+1,last_status=$3,last_error=NULL WHERE outbox_id=$1 AND endpoint_id=$2", item.EventID, item.EndpointID, status)
		return err
	}
	message := "webhook returned non-success status"
	if deliveryErr != nil {
		message = deliveryErr.Error()
	}
	if len(message) > 500 {
		message = message[:500]
	}
	seconds := int64(1) << min(item.Attempts, 8)
	if seconds > 300 {
		seconds = 300
	}
	_, err := s.pool.Exec(ctx, "UPDATE webhook_deliveries SET attempts=attempts+1,locked_until=NULL,next_attempt_at=now()+($3 * interval '1 second'),last_status=$4,last_error=$5 WHERE outbox_id=$1 AND endpoint_id=$2", item.EventID, item.EndpointID, seconds, status, message)
	return err
}
func (s *Store) Reconcile(ctx context.Context) (int64, int64, error) {
	var unbalanced, projectionMismatch int64
	err := s.pool.QueryRow(ctx, "SELECT count(*) FROM (SELECT transfer_id FROM ledger_entries GROUP BY transfer_id HAVING count(*)<>2 OR sum(CASE WHEN side='debit' THEN amount_minor ELSE -amount_minor END)<>0) q").Scan(&unbalanced)
	if err != nil {
		return 0, 0, fmt.Errorf("count unbalanced transfers: %w", err)
	}
	err = s.pool.QueryRow(ctx, "SELECT count(*) FROM accounts a LEFT JOIN (SELECT account_id,sum(CASE WHEN side='credit' THEN amount_minor ELSE -amount_minor END) AS balance FROM ledger_entries GROUP BY account_id) p ON p.account_id=a.id WHERE a.available_minor<>COALESCE(p.balance,0)").Scan(&projectionMismatch)
	return unbalanced, projectionMismatch, err
}
func (s *Store) StaleOutbox(ctx context.Context, olderThan time.Duration) (int64, error) {
	var count int64
	err := s.pool.QueryRow(ctx, "SELECT count(*) FROM outbox_events WHERE published_at IS NULL AND created_at<now()-$1::interval", fmt.Sprintf("%f seconds", olderThan.Seconds())).Scan(&count)
	return count, err
}
