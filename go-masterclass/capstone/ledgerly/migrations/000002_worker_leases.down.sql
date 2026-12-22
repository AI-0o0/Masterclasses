ALTER TABLE webhook_deliveries DROP COLUMN IF EXISTS locked_until;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS available_at;
