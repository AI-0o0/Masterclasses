import test from "node:test";
import assert from "node:assert/strict";
import pg from "pg";
import { TransferFailure, TransferUseCase } from "@ledgerly/domain";
import { PgTransferStore } from "@ledgerly/platform";

const databaseUrl = process.env.DATABASE_URL;

test("Ledgerly PostgreSQL integration prerequisites are explicit", async (t) => {
  if (!databaseUrl) {
    t.skip("set DATABASE_URL to run PostgreSQL integration checks");
    return;
  }
  const pool = new pg.Pool({ connectionString: databaseUrl });
  t.after(async () => pool.end());
  const result = await pool.query(
    "SELECT to_regclass('public.accounts') AS accounts, to_regclass('public.ledger_postings') AS postings, to_regclass('public.schema_versions') AS migrations",
  );
  assert.equal(result.rows[0].accounts, "accounts");
  assert.equal(result.rows[0].postings, "ledger_postings");
  assert.equal(result.rows[0].migrations, "schema_versions");
});

test("concurrent transfers serialize, replay, and preserve balances", async (t) => {
  if (!databaseUrl) {
    t.skip("set DATABASE_URL to run PostgreSQL integration checks");
    return;
  }
  const pool = new pg.Pool({ connectionString: databaseUrl });
  const tenantId = "00000000-0000-4000-8000-000000000091";
  const userId = "00000000-0000-4000-8000-000000000092";
  const fromId = "00000000-0000-4000-8000-000000000093";
  const toId = "00000000-0000-4000-8000-000000000094";
  const otherId = "00000000-0000-4000-8000-000000000095";
  const cleanup = async () => {
    await pool.query(
      "ALTER TABLE ledger_postings DISABLE TRIGGER ledger_postings_append_only",
    );
    await pool.query(
      "ALTER TABLE audit_logs DISABLE TRIGGER audit_logs_append_only",
    );
    await pool.query(
      "ALTER TABLE transfers DISABLE TRIGGER transfer_immutable",
    );
    await pool.query("DELETE FROM audit_logs WHERE tenant_id = $1", [tenantId]);
    await pool.query("DELETE FROM outbox_events WHERE tenant_id = $1", [
      tenantId,
    ]);
    await pool.query("DELETE FROM ledger_postings WHERE tenant_id = $1", [
      tenantId,
    ]);
    await pool.query("DELETE FROM transfers WHERE tenant_id = $1", [tenantId]);
    await pool.query("DELETE FROM idempotency_records WHERE tenant_id = $1", [
      tenantId,
    ]);
    await pool.query("DELETE FROM accounts WHERE tenant_id = $1", [tenantId]);
    await pool.query("DELETE FROM memberships WHERE tenant_id = $1", [
      tenantId,
    ]);
    await pool.query("DELETE FROM users WHERE id = $1", [userId]);
    await pool.query("DELETE FROM organizations WHERE id = $1", [tenantId]);
    await pool.query(
      "ALTER TABLE ledger_postings ENABLE TRIGGER ledger_postings_append_only",
    );
    await pool.query(
      "ALTER TABLE audit_logs ENABLE TRIGGER audit_logs_append_only",
    );
    await pool.query("ALTER TABLE transfers ENABLE TRIGGER transfer_immutable");
  };
  t.after(async () => {
    await cleanup();
    await pool.end();
  });
  await cleanup();
  await pool.query(
    "INSERT INTO organizations (id, name, normalized_name) VALUES ($1, $2, $2)",
    [tenantId, "integration-tenant"],
  );
  await pool.query(
    "INSERT INTO users (id, email, normalized_email, password_hash) VALUES ($1, $2, $2, 'test')",
    [userId, `${userId}@test.invalid`],
  );
  await pool.query(
    "INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'operator')",
    [tenantId, userId],
  );
  await pool.query(
    "INSERT INTO accounts (id, tenant_id, owner_id, currency, balance_minor) VALUES ($1, $2, $3, 'USD', 100), ($4, $2, $3, 'USD', 0), ($5, $2, $3, 'USD', 0)",
    [fromId, tenantId, userId, toId, otherId],
  );
  const useCase = new TransferUseCase(new PgTransferStore(pool));
  const command = (transferId, toAccountId, key, amountMinor) => ({
    transferId,
    tenantId,
    actorId: userId,
    route: "integration.transfer",
    idempotencyKey: key,
    fromAccountId: fromId,
    toAccountId,
    currency: "USD",
    amountMinor: BigInt(amountMinor),
  });
  const first = command(
    "00000000-0000-4000-8000-000000000096",
    toId,
    "same-key",
    60,
  );
  const second = command(
    "00000000-0000-4000-8000-000000000097",
    otherId,
    "other-key",
    60,
  );
  const results = await Promise.allSettled([
    useCase.execute(first),
    useCase.execute(second),
  ]);
  assert.equal(
    results.filter((result) => result.status === "fulfilled").length,
    1,
  );
  assert.equal(
    results.filter(
      (result) =>
        result.status === "rejected" &&
        result.reason instanceof TransferFailure &&
        result.reason.reason === "insufficient_funds",
    ).length,
    1,
  );
  const replay = await useCase.execute(first);
  assert.equal(replay.replayed, true);
  await assert.rejects(
    useCase.execute({ ...first, amountMinor: 61n }),
    (error) => error instanceof TransferFailure && error.reason === "conflict",
  );
  const balances = await pool.query(
    "SELECT id, balance_minor::text AS balance FROM accounts WHERE tenant_id = $1 ORDER BY id",
    [tenantId],
  );
  assert.deepEqual(balances.rows, [
    { id: fromId, balance: "40" },
    { id: toId, balance: "60" },
    { id: otherId, balance: "0" },
  ]);
});
