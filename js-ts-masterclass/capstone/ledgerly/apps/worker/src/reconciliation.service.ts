import { Inject, Injectable } from "@nestjs/common";
import type { Pool } from "pg";
import { WORKER_POOL } from "./tokens.js";

@Injectable()
export class ReconciliationService {
  public constructor(@Inject(WORKER_POOL) private readonly pool: Pool) {}

  public async runDaily(businessDate: string) {
    const client = await this.pool.connect();
    try {
      await client.query("BEGIN ISOLATION LEVEL REPEATABLE READ");
      const existing = await client.query<{ id: string; status: string }>(
        "SELECT id, status FROM reconciliation_runs WHERE business_date = $1 FOR UPDATE",
        [businessDate],
      );
      if (
        existing.rows[0]?.status === "passed" ||
        existing.rows[0]?.status === "discrepancy"
      ) {
        await client.query("COMMIT");
        return existing.rows[0];
      }
      const run =
        existing.rows[0] ??
        (
          await client.query<{ id: string }>(
            "INSERT INTO reconciliation_runs (business_date, status) VALUES ($1, 'running') RETURNING id",
            [businessDate],
          )
        ).rows[0];
      if (run === undefined)
        throw new Error("Reconciliation run was not created");
      const projection = await client.query<{
        currency: string;
        account_id: string;
        projected: string;
        posted: string;
      }>(
        "SELECT a.currency, a.id AS account_id, a.balance_minor::text AS projected, coalesce(sum(CASE WHEN p.side = 'credit' THEN p.amount_minor ELSE -p.amount_minor END), 0)::text AS posted FROM accounts a LEFT JOIN ledger_postings p ON p.tenant_id = a.tenant_id AND p.account_id = a.id  GROUP BY a.currency, a.id, a.balance_minor HAVING a.balance_minor <> coalesce(sum(CASE WHEN p.side = 'credit' THEN p.amount_minor ELSE -p.amount_minor END), 0)",
      );
      const totals = await client.query<{
        currency: string;
        debits: string;
        credits: string;
      }>(
        "SELECT tenant_id,currency, coalesce(sum(amount_minor) FILTER (WHERE side = 'debit'), 0)::text AS debits, coalesce(sum(amount_minor) FILTER (WHERE side = 'credit'), 0)::text AS credits FROM ledger_postings GROUP BY tenant_id,currency HAVING coalesce(sum(amount_minor) FILTER (WHERE side = 'debit'), 0) <> coalesce(sum(amount_minor) FILTER (WHERE side = 'credit'), 0)",
      );
      const incomplete = await client.query<{ count: string }>(
        "SELECT count(*)::text AS count FROM transfers WHERE status = 'pending'",
      );
      const balances = await client.query(
        "SELECT tenant_id,currency,sum(balance_minor)::text AS imbalance FROM accounts GROUP BY tenant_id,currency HAVING sum(balance_minor)<>0",
      );
      const report = {
        balanceMismatches: balances.rows,
        projectionMismatches: projection.rows,
        ledgerCurrencyMismatches: totals.rows,
        incompleteTransfers: incomplete.rows[0]?.count ?? "0",
      };
      const status =
        !balances.rows.length &&
        projection.rows.length === 0 &&
        totals.rows.length === 0 &&
        report.incompleteTransfers === "0"
          ? "passed"
          : "discrepancy";
      await client.query(
        "UPDATE reconciliation_runs SET status = $2, report = $3::jsonb, completed_at = now() WHERE id = $1",
        [run.id, status, JSON.stringify(report)],
      );
      await client.query("COMMIT");
      return { id: run.id, status, report };
    } catch (error) {
      await client.query("ROLLBACK").catch(() => undefined);
      throw error;
    } finally {
      client.release();
    }
  }
}
