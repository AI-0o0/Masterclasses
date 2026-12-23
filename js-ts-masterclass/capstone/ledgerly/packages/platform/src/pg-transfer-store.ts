import { createHash, randomUUID } from "node:crypto";
import type { Pool } from "pg";
import type {
  Posting,
  TransferCommand,
  TransferResult,
  TransferStore,
} from "@ledgerly/domain";

import {
  MAX_MINOR_UNITS,
  TransferFailure,
  type Currency,
} from "@ledgerly/domain";
type AccountRow = {
  id: string;
  currency: string;
  balance_minor: string;
  status: string;
  owner_id: string;
  role: string;
};
type IdempotencyRow = {
  request_hash: string;
  status_code: number;
  response_json: {
    transferId: string;
    tenantId: string;
    currency: Currency;
    amountMinor: string;
  } | null;
};

function requestHash(command: TransferCommand): string {
  const canonical = JSON.stringify({
    actor: command.actorId,
    fromAccountId: command.fromAccountId,
    toAccountId: command.toAccountId,
    currency: command.currency,
    amountMinor: command.amountMinor.toString(),
  });
  return createHash("sha256").update(canonical).digest("hex");
}

export class PgTransferStore implements TransferStore {
  public constructor(private readonly pool: Pool) {}

  public async executeAtomic(
    command: TransferCommand,
    postings: readonly Posting[],
  ): Promise<TransferResult> {
    const client = await this.pool.connect();
    const hash = requestHash(command);
    try {
      await client.query("BEGIN");
      await client.query(
        "INSERT INTO idempotency_records (tenant_id, route, key, request_hash) VALUES ($1, $2, $3, $4) ON CONFLICT (tenant_id, route, key) DO NOTHING",
        [command.tenantId, command.route, command.idempotencyKey, hash],
      );
      const idempotency = await client.query<IdempotencyRow>(
        "SELECT request_hash, status_code, response_json FROM idempotency_records WHERE tenant_id = $1 AND route = $2 AND key = $3 FOR UPDATE",
        [command.tenantId, command.route, command.idempotencyKey],
      );
      const prior = idempotency.rows[0];
      if (prior === undefined)
        throw new Error("Idempotency record missing after claim");
      if (prior.request_hash !== hash) throw new TransferFailure("conflict");
      if (prior.response_json !== null) {
        await client.query("COMMIT");
        return { ...prior.response_json, replayed: true };
      }

      const accountRows = await client.query<AccountRow>(
        `SELECT a.id,a.owner_id,a.status,a.currency,a.balance_minor::text,m.role FROM accounts a
         JOIN memberships m ON m.tenant_id=a.tenant_id AND m.user_id=$3 AND m.role IN ('admin','operator','customer')
         WHERE a.tenant_id=$1 AND a.id=ANY($2::uuid[]) AND NOT a.is_system ORDER BY a.id FOR UPDATE OF a FOR SHARE OF m`,
        [
          command.tenantId,
          [command.fromAccountId, command.toAccountId],
          command.actorId,
        ],
      );
      const accounts = new Map(accountRows.rows.map((row) => [row.id, row]));
      const from = accounts.get(command.fromAccountId);
      const to = accounts.get(command.toAccountId);
      if (
        !from ||
        !to ||
        (from.role === "customer" && from.owner_id !== command.actorId)
      )
        throw new TransferFailure("not_found");
      if (from.status !== "open" || to.status !== "open")
        throw new TransferFailure("closed");
      if (
        from.currency !== command.currency ||
        to.currency !== command.currency
      ) {
        throw new TransferFailure("currency_mismatch");
      }
      if (BigInt(from.balance_minor) < command.amountMinor)
        throw new TransferFailure("insufficient_funds");
      if (BigInt(to.balance_minor) + command.amountMinor > MAX_MINOR_UNITS)
        throw new TransferFailure("invalid_amount");

      await client.query(
        "INSERT INTO transfers (id, tenant_id, from_account_id, to_account_id, currency, amount_minor, status, route, request_key) VALUES ($1, $2, $3, $4, $5, $6, 'posted',$7,$8)",
        [
          command.transferId,
          command.tenantId,
          command.fromAccountId,
          command.toAccountId,
          command.currency,
          command.amountMinor.toString(),
          command.route,
          command.idempotencyKey,
        ],
      );
      await client.query(
        "UPDATE accounts SET balance_minor = balance_minor - $3::bigint, version = version + 1 WHERE tenant_id = $1 AND id = $2",
        [
          command.tenantId,
          command.fromAccountId,
          command.amountMinor.toString(),
        ],
      );
      await client.query(
        "UPDATE accounts SET balance_minor = balance_minor + $3::bigint, version = version + 1 WHERE tenant_id = $1 AND id = $2",
        [command.tenantId, command.toAccountId, command.amountMinor.toString()],
      );
      for (const posting of postings) {
        await client.query(
          "INSERT INTO ledger_postings (id, tenant_id, transfer_id, account_id, currency, side, amount_minor) VALUES ($1, $2, $3, $4, $5, $6, $7)",
          [
            posting.id,
            posting.tenantId,
            posting.transferId,
            posting.accountId,
            posting.currency,
            posting.side,
            posting.amount.minor.toString(),
          ],
        );
      }
      await client.query(
        "INSERT INTO audit_logs (id, tenant_id, actor_id, action, subject_id, metadata) VALUES ($1, $2, $3, 'transfer.created', $4, $5::jsonb)",
        [
          randomUUID(),
          command.tenantId,
          command.actorId ?? null,
          command.transferId,
          JSON.stringify({ route: command.route }),
        ],
      );
      await client.query(
        "INSERT INTO outbox_events (id, tenant_id, event_type, payload) VALUES ($1, $2, 'transfer.created', $3::jsonb)",
        [
          command.transferId,
          command.tenantId,
          JSON.stringify({
            transferId: command.transferId,
            currency: command.currency,
            amountMinor: command.amountMinor.toString(),
          }),
        ],
      );
      const response = {
        transferId: command.transferId,
        tenantId: command.tenantId,
        currency: command.currency,
        amountMinor: command.amountMinor.toString(),
      };
      await client.query(
        "UPDATE idempotency_records SET status_code = 201, response_json = $4::jsonb WHERE tenant_id = $1 AND route = $2 AND key = $3",
        [
          command.tenantId,
          command.route,
          command.idempotencyKey,
          JSON.stringify(response),
        ],
      );
      await client.query("COMMIT");
      return { ...response, replayed: false };
    } catch (error) {
      await client.query("ROLLBACK").catch(() => undefined);
      throw error;
    } finally {
      client.release();
    }
  }
}
