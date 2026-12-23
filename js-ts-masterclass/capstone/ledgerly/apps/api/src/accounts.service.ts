import { BadRequestException, NotFoundException } from "@nestjs/common";
import type { Pool } from "pg";
import type { Currency } from "@ledgerly/domain";
import type { Principal } from "./auth.service.js";

type AccountRow = {
  id: string;
  tenant_id: string;
  owner_id: string;
  currency: Currency;
  balance_minor: string;
  status: string;
  created_at: Date;
};

export class AccountsService {
  public constructor(private readonly pool: Pool) {}

  public async create(
    principal: Principal,
    ownerId: string,
    currency: Currency,
  ) {
    const result = await this.pool.query<AccountRow>(
      `WITH created AS (INSERT INTO accounts(tenant_id,owner_id,currency) SELECT tenant_id,user_id,$3 FROM memberships WHERE tenant_id=$1 AND user_id=$2 RETURNING *), audited AS (INSERT INTO audit_logs(tenant_id,actor_id,action,subject_id) SELECT tenant_id,$4,'account.created',id FROM created) SELECT * FROM created`,
      [principal.tenantId, ownerId, currency, principal.userId],
    );
    const account = result.rows[0];
    if (!account) throw new NotFoundException();
    return this.toResponse(account);
  }

  public async get(principal: Principal, id: string) {
    const result = await this.pool.query<AccountRow>(
      "SELECT id, tenant_id, owner_id, currency, balance_minor::text, status, created_at FROM accounts WHERE tenant_id = $1 AND id = $2 AND is_system = false",
      [principal.tenantId, id],
    );
    const account = result.rows[0];
    if (
      !account ||
      (principal.role === "customer" && account.owner_id !== principal.userId)
    )
      throw new NotFoundException("Account not found");
    return this.toResponse(account);
  }

  public async balance(principal: Principal, id: string) {
    const account = await this.get(principal, id);
    return {
      accountId: account.id,
      currency: account.currency,
      amountMinor: account.balanceMinor,
    };
  }

  public async transactions(
    principal: Principal,
    accountId: string,
    cursor: string | undefined,
    limit: number,
  ) {
    await this.get(principal, accountId);
    const decoded = cursor === undefined ? null : this.decodeCursor(cursor);
    const result = await this.pool.query<{
      id: string;
      transfer_id: string;
      side: string;
      currency: Currency;
      amount_minor: string;
      created_at: string;
    }>(
      `SELECT id, transfer_id, side, currency, amount_minor::text, to_char(created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"') AS created_at FROM ledger_postings WHERE tenant_id = $1 AND account_id = $2 AND ($3::timestamptz IS NULL OR (created_at,id)<($3,$4)) ORDER BY ledger_postings.created_at DESC, id DESC LIMIT $5`,
      [
        principal.tenantId,
        accountId,
        decoded?.createdAt ?? null,
        decoded?.id ?? null,
        Math.min(Math.max(limit, 1), 100) + 1,
      ],
    );
    const hasMore = result.rows.length > limit;
    const rows = result.rows.slice(0, limit);
    const last = rows.at(-1);
    return {
      items: rows.map((row) => ({
        id: row.id,
        transferId: row.transfer_id,
        side: row.side,
        currency: row.currency,
        amountMinor: row.amount_minor,
        createdAt: row.created_at,
      })),
      nextCursor:
        hasMore && last !== undefined
          ? Buffer.from(
              JSON.stringify({ createdAt: last.created_at, id: last.id }),
            ).toString("base64url")
          : null,
    };
  }

  private decodeCursor(cursor: string): { createdAt: string; id: string } {
    try {
      const parsed: unknown = JSON.parse(
        Buffer.from(cursor, "base64url").toString("utf8"),
      );
      if (
        typeof parsed !== "object" ||
        parsed === null ||
        !("createdAt" in parsed) ||
        !("id" in parsed)
      ) {
        throw new Error("invalid cursor");
      }
      const createdAt = parsed.createdAt;
      const id = parsed.id;
      if (
        typeof createdAt !== "string" ||
        Number.isNaN(Date.parse(createdAt)) ||
        typeof id !== "string"
      ) {
        throw new Error("invalid cursor");
      }
      return { createdAt, id };
    } catch {
      throw new BadRequestException("Invalid transaction cursor");
    }
  }

  private toResponse(row: AccountRow) {
    return {
      id: row.id,
      tenantId: row.tenant_id,
      ownerId: row.owner_id,
      currency: row.currency,
      balanceMinor: row.balance_minor,
      status: row.status,
      createdAt: row.created_at.toISOString(),
    };
  }
}
