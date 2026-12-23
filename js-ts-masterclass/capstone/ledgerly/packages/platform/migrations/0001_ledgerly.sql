CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE organizations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL,
  normalized_name text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email text NOT NULL,
  normalized_email text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE memberships (
  tenant_id uuid NOT NULL REFERENCES organizations(id),
  user_id uuid NOT NULL REFERENCES users(id),
  role text NOT NULL CHECK (role IN ('admin', 'operator', 'auditor', 'customer')),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id)
);
CREATE INDEX memberships_user_tenant_idx ON memberships (user_id, tenant_id);
CREATE INDEX memberships_tenant_role_idx ON memberships (tenant_id, role);

CREATE TABLE refresh_tokens (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  user_id uuid NOT NULL,
  family_id uuid NOT NULL,
  token_digest bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (tenant_id, user_id) REFERENCES memberships (tenant_id, user_id)
);
CREATE INDEX refresh_tokens_active_family_idx ON refresh_tokens (family_id, expires_at) WHERE revoked_at IS NULL;

CREATE TABLE accounts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES organizations(id),
  owner_id uuid NOT NULL,
  currency char(3) NOT NULL CHECK (currency IN ('USD', 'EUR', 'GBP')),
  balance_minor bigint NOT NULL DEFAULT 0 CHECK (balance_minor >= 0),
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'frozen', 'closed')),
  is_system boolean NOT NULL DEFAULT false,
  version bigint NOT NULL DEFAULT 0 CHECK (version >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, id, currency),
  FOREIGN KEY (tenant_id, owner_id) REFERENCES memberships (tenant_id, user_id)
);
CREATE INDEX accounts_tenant_owner_currency_idx ON accounts (tenant_id, owner_id, currency);

CREATE TABLE transfers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL REFERENCES organizations(id),
  from_account_id uuid NOT NULL,
  to_account_id uuid NOT NULL,
  currency char(3) NOT NULL CHECK (currency IN ('USD', 'EUR', 'GBP')),
  amount_minor bigint NOT NULL CHECK (amount_minor > 0),
  status text NOT NULL CHECK (status IN ('pending', 'posted', 'rejected')),
  created_at timestamptz NOT NULL DEFAULT now(),
  CHECK (from_account_id <> to_account_id),
  UNIQUE (tenant_id, id),
  FOREIGN KEY (tenant_id, from_account_id, currency) REFERENCES accounts (tenant_id, id, currency),
  FOREIGN KEY (tenant_id, to_account_id, currency) REFERENCES accounts (tenant_id, id, currency)
);
CREATE INDEX transfers_tenant_cursor_idx ON transfers (tenant_id, created_at DESC, id DESC);

CREATE TABLE ledger_postings (
  id text PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transfer_id uuid NOT NULL,
  account_id uuid NOT NULL,
  currency char(3) NOT NULL,
  side text NOT NULL CHECK (side IN ('debit', 'credit')),
  amount_minor bigint NOT NULL CHECK (amount_minor > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (tenant_id, transfer_id) REFERENCES transfers (tenant_id, id),
  FOREIGN KEY (tenant_id, account_id, currency) REFERENCES accounts (tenant_id, id, currency)
);
CREATE INDEX ledger_account_cursor_idx ON ledger_postings (tenant_id, account_id, created_at DESC, id DESC);
CREATE INDEX ledger_transfer_idx ON ledger_postings (tenant_id, transfer_id);
CREATE INDEX ledger_currency_time_idx ON ledger_postings (tenant_id, currency, created_at);

CREATE TABLE idempotency_records (
  tenant_id uuid NOT NULL REFERENCES organizations(id),
  route text NOT NULL,
  key text NOT NULL,
  request_hash char(64) NOT NULL,
  status_code integer,
  response_json jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL DEFAULT (now() + interval '24 hours'),
  PRIMARY KEY (tenant_id, route, key),
  CHECK ((status_code IS NULL) = (response_json IS NULL))
);
CREATE INDEX idempotency_expiry_idx ON idempotency_records (expires_at);

CREATE TABLE audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES organizations(id),
  actor_id uuid,
  action text NOT NULL,
  subject_id text NOT NULL,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_tenant_cursor_idx ON audit_logs (tenant_id, created_at DESC, id DESC);
CREATE INDEX audit_tenant_actor_idx ON audit_logs (tenant_id, actor_id, created_at DESC);

CREATE TABLE outbox_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL REFERENCES organizations(id),
  event_type text NOT NULL,
  payload jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  published_at timestamptz,
  attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  next_attempt_at timestamptz NOT NULL DEFAULT now(),
  dead_at timestamptz,
  lease_owner text,
  leased_until timestamptz
);
CREATE INDEX outbox_pending_idx ON outbox_events (next_attempt_at, created_at) WHERE published_at IS NULL;

CREATE TABLE webhooks (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES organizations(id),
  destination text NOT NULL,
  events text[] NOT NULL DEFAULT ARRAY['*']::text[],
  encrypted_secret bytea NOT NULL,
  secret_version integer NOT NULL DEFAULT 1 CHECK (secret_version > 0),
  enabled boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX webhooks_tenant_enabled_idx ON webhooks (tenant_id, enabled);

CREATE TABLE webhook_deliveries (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  webhook_id uuid NOT NULL REFERENCES webhooks(id),
  outbox_event_id uuid NOT NULL REFERENCES outbox_events(id),
  attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  next_attempt_at timestamptz NOT NULL DEFAULT now(),
  delivered_at timestamptz,
  dead_at timestamptz,
  last_error text,
  lease_owner text,
  leased_until timestamptz,
  UNIQUE (webhook_id, outbox_event_id)
);
CREATE INDEX webhook_retry_idx ON webhook_deliveries (next_attempt_at) WHERE delivered_at IS NULL;

CREATE TABLE reconciliation_runs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  business_date date NOT NULL UNIQUE,
  started_at timestamptz NOT NULL DEFAULT now(),
  completed_at timestamptz,
  status text NOT NULL CHECK (status IN ('running', 'passed', 'discrepancy', 'failed')),
  report jsonb NOT NULL DEFAULT '{}'::jsonb
);
CREATE INDEX reconciliation_status_started_idx ON reconciliation_runs (status, started_at DESC);

CREATE FUNCTION reject_immutable_history_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION '% rows are append-only', TG_TABLE_NAME USING ERRCODE = '55000';
END;
$$;
CREATE TRIGGER ledger_postings_append_only BEFORE UPDATE OR DELETE ON ledger_postings
  FOR EACH ROW EXECUTE FUNCTION reject_immutable_history_change();
CREATE TRIGGER audit_logs_append_only BEFORE UPDATE OR DELETE ON audit_logs
  FOR EACH ROW EXECUTE FUNCTION reject_immutable_history_change();

CREATE FUNCTION assert_posted_transfer_balanced() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  posting_count integer;
  debit_total bigint;
  credit_total bigint;
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM transfers WHERE tenant_id = NEW.tenant_id AND id = NEW.transfer_id AND status = 'posted'
  ) THEN RETURN NULL; END IF;
  SELECT count(*),
         coalesce(sum(amount_minor) FILTER (WHERE side = 'debit'), 0),
         coalesce(sum(amount_minor) FILTER (WHERE side = 'credit'), 0)
    INTO posting_count, debit_total, credit_total
    FROM ledger_postings WHERE tenant_id = NEW.tenant_id AND transfer_id = NEW.transfer_id;
  IF posting_count <> 2 OR debit_total <> credit_total THEN
    RAISE EXCEPTION 'posted transfer % must have two balanced postings', NEW.transfer_id USING ERRCODE = '23514';
  END IF;
  RETURN NULL;
END;
$$;
CREATE CONSTRAINT TRIGGER ledger_transfer_balance_check
  AFTER INSERT ON ledger_postings DEFERRABLE INITIALLY DEFERRED
  FOR EACH ROW EXECUTE FUNCTION assert_posted_transfer_balanced();

REVOKE UPDATE, DELETE ON ledger_postings, audit_logs FROM PUBLIC;
