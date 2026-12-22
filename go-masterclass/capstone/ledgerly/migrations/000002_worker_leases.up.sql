ALTER TABLE outbox_events
  ADD COLUMN IF NOT EXISTS available_at timestamptz NOT NULL DEFAULT now();

ALTER TABLE webhook_deliveries
  ADD COLUMN IF NOT EXISTS locked_until timestamptz;
