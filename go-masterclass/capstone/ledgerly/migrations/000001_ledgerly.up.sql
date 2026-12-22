CREATE TABLE IF NOT EXISTS organizations (
  id uuid PRIMARY KEY, name text NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 120), created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS users (
  id uuid PRIMARY KEY, email text NOT NULL, password_hash text NOT NULL, disabled_at timestamptz, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_uq ON users (lower(email));
CREATE TABLE IF NOT EXISTS memberships (
  organization_id uuid NOT NULL REFERENCES organizations(id), user_id uuid NOT NULL REFERENCES users(id), role text NOT NULL CHECK (role IN ('admin','operator','auditor','customer')), created_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY (organization_id,user_id)
);
CREATE INDEX IF NOT EXISTS memberships_user_idx ON memberships (user_id,organization_id);
CREATE TABLE IF NOT EXISTS currencies (
  code text PRIMARY KEY CHECK (code ~ '^[A-Z]{3}$'), minor_exponent smallint NOT NULL CHECK (minor_exponent BETWEEN 0 AND 4), enabled boolean NOT NULL DEFAULT true
);
INSERT INTO currencies(code,minor_exponent) VALUES ('USD',2),('EUR',2),('GBP',2),('JPY',0) ON CONFLICT (code) DO NOTHING;
CREATE TABLE IF NOT EXISTS accounts (
  id uuid PRIMARY KEY, organization_id uuid NOT NULL REFERENCES organizations(id), owner_user_id uuid NOT NULL REFERENCES users(id), currency text NOT NULL REFERENCES currencies(code), available_minor bigint NOT NULL DEFAULT 0, allow_overdraft boolean NOT NULL DEFAULT false, is_internal boolean NOT NULL DEFAULT false, status text NOT NULL DEFAULT 'open' CHECK(status IN ('open','frozen','closed')), created_at timestamptz NOT NULL DEFAULT now(), CHECK (allow_overdraft OR available_minor >= 0)
);
CREATE INDEX IF NOT EXISTS accounts_tenant_id_idx ON accounts (organization_id,id);
CREATE INDEX IF NOT EXISTS accounts_owner_idx ON accounts (organization_id,owner_user_id,created_at DESC,id DESC);
CREATE UNIQUE INDEX IF NOT EXISTS accounts_internal_currency_uq ON accounts (organization_id,currency) WHERE is_internal;
CREATE TABLE IF NOT EXISTS transfers (
  id uuid PRIMARY KEY, organization_id uuid NOT NULL REFERENCES organizations(id), from_account_id uuid NOT NULL REFERENCES accounts(id), to_account_id uuid NOT NULL REFERENCES accounts(id), currency text NOT NULL REFERENCES currencies(code), amount_minor bigint NOT NULL CHECK (amount_minor > 0), kind text NOT NULL DEFAULT 'transfer' CHECK(kind IN ('transfer','funding')), status text NOT NULL CHECK(status='posted'), created_at timestamptz NOT NULL DEFAULT now(), CHECK(from_account_id <> to_account_id)
);
CREATE INDEX IF NOT EXISTS transfers_tenant_created_idx ON transfers (organization_id,created_at DESC,id DESC);
CREATE INDEX IF NOT EXISTS transfers_source_created_idx ON transfers (organization_id,from_account_id,created_at DESC,id DESC);
CREATE TABLE IF NOT EXISTS ledger_entries (
  id bigserial PRIMARY KEY, transfer_id uuid NOT NULL REFERENCES transfers(id), organization_id uuid NOT NULL REFERENCES organizations(id), account_id uuid NOT NULL REFERENCES accounts(id), currency text NOT NULL REFERENCES currencies(code), side text NOT NULL CHECK(side IN ('debit','credit')), amount_minor bigint NOT NULL CHECK(amount_minor > 0), created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ledger_transfer_side_idx ON ledger_entries (transfer_id,side);
CREATE INDEX IF NOT EXISTS ledger_account_created_idx ON ledger_entries (organization_id,account_id,created_at DESC,id DESC);
CREATE OR REPLACE FUNCTION ledger_entries_immutable() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'ledger entries are immutable'; END; $$;
DROP TRIGGER IF EXISTS ledger_entries_immutable_trigger ON ledger_entries;
CREATE TRIGGER ledger_entries_immutable_trigger BEFORE UPDATE OR DELETE ON ledger_entries FOR EACH ROW EXECUTE FUNCTION ledger_entries_immutable();
CREATE TABLE IF NOT EXISTS idempotency_keys (
  organization_id uuid NOT NULL REFERENCES organizations(id), route text NOT NULL, key text NOT NULL, request_hash bytea NOT NULL, response_json jsonb NOT NULL, transfer_id uuid REFERENCES transfers(id), created_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY (organization_id,route,key)
);
CREATE TABLE IF NOT EXISTS refresh_tokens (
  digest bytea PRIMARY KEY, user_id uuid NOT NULL REFERENCES users(id), organization_id uuid NOT NULL REFERENCES organizations(id), expires_at timestamptz NOT NULL, consumed_at timestamptz, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS refresh_user_expiry_idx ON refresh_tokens (user_id,expires_at);
CREATE TABLE IF NOT EXISTS outbox_events (
  id uuid PRIMARY KEY, organization_id uuid NOT NULL REFERENCES organizations(id), event_type text NOT NULL, payload jsonb NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), published_at timestamptz, attempts integer NOT NULL DEFAULT 0 CHECK(attempts >= 0), last_error text
);
CREATE INDEX IF NOT EXISTS outbox_pending_idx ON outbox_events (created_at,id) WHERE published_at IS NULL;
CREATE TABLE IF NOT EXISTS webhook_endpoints (
  id uuid PRIMARY KEY, organization_id uuid NOT NULL REFERENCES organizations(id), url text NOT NULL CHECK(url LIKE 'https://%'), encrypted_secret bytea NOT NULL, active boolean NOT NULL DEFAULT true, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS webhook_tenant_active_idx ON webhook_endpoints (organization_id,active);
CREATE TABLE IF NOT EXISTS webhook_deliveries (
  outbox_id uuid NOT NULL REFERENCES outbox_events(id), endpoint_id uuid NOT NULL REFERENCES webhook_endpoints(id), attempts integer NOT NULL DEFAULT 0, next_attempt_at timestamptz NOT NULL DEFAULT now(), delivered_at timestamptz, last_status integer, last_error text, PRIMARY KEY(outbox_id,endpoint_id)
);
CREATE INDEX IF NOT EXISTS webhook_due_idx ON webhook_deliveries(next_attempt_at) WHERE delivered_at IS NULL;
CREATE TABLE IF NOT EXISTS audit_logs (
  id bigserial PRIMARY KEY, organization_id uuid NOT NULL REFERENCES organizations(id), actor_user_id uuid REFERENCES users(id), action text NOT NULL, target_id text NOT NULL, request_id text NOT NULL, metadata jsonb NOT NULL DEFAULT '{}'::jsonb, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS audit_tenant_created_idx ON audit_logs (organization_id,created_at DESC,id DESC);
