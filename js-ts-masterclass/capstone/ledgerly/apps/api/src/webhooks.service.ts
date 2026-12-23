import { BadRequestException } from "@nestjs/common";
import type { Pool } from "pg";
import {
  encryptWebhookSecret,
  signWebhookPayload,
  validateWebhookDestination,
  verifyWebhookSignature,
  type LedgerlyConfig,
} from "@ledgerly/platform";
import type { Principal } from "./auth.service.js";

export class WebhooksService {
  public constructor(
    private readonly pool: Pool,
    private readonly config: LedgerlyConfig,
  ) {}

  public async create(
    principal: Principal,
    destination: string,
    events: readonly string[],
    secret: string,
  ) {
    let url: URL;
    try {
      url = await validateWebhookDestination(destination);
    } catch (error) {
      throw new BadRequestException(
        error instanceof Error ? error.message : "Unsafe webhook destination",
      );
    }
    const sealed = encryptWebhookSecret(
      secret,
      Buffer.from(this.config.WEBHOOK_KEY, "base64"),
    );
    const client = await this.pool.connect();
    try {
      await client.query("BEGIN");
      const result = await client.query<{ id: string; created_at: Date }>(
        "INSERT INTO webhooks (tenant_id, destination, events, encrypted_secret) VALUES ($1, $2, $3, $4) RETURNING id, created_at",
        [principal.tenantId, url.toString(), events, sealed],
      );
      const row = result.rows[0];
      if (row === undefined) throw new Error("Webhook insert returned no row");
      await client.query(
        "INSERT INTO audit_logs (tenant_id, actor_id, action, subject_id, metadata) VALUES ($1, $2, 'webhook.created', $3, $4::jsonb)",
        [
          principal.tenantId,
          principal.userId,
          row.id,
          JSON.stringify({ events, destinationHost: url.hostname }),
        ],
      );
      await client.query("COMMIT");
      return {
        id: row.id,
        destination: url.toString(),
        events,
        createdAt: row.created_at.toISOString(),
      };
    } catch (error) {
      await client.query("ROLLBACK").catch(() => undefined);
      throw error;
    } finally {
      client.release();
    }
  }

  public signPayload(secret: string, payload: string): string {
    return signWebhookPayload(secret, payload);
  }

  public verifySignature(
    secret: string,
    payload: string,
    signature: string,
  ): boolean {
    return verifyWebhookSignature(secret, payload, signature);
  }
}
