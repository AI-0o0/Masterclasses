import { randomUUID } from "node:crypto";
import {
  Inject,
  Injectable,
  type OnApplicationBootstrap,
  type OnApplicationShutdown,
} from "@nestjs/common";
import { setTimeout as delay } from "node:timers/promises";
import type { Pool } from "pg";
import {
  decryptWebhookSecret,
  signWebhookPayload,
  postWebhook,
  type EventBroker,
  type EventEnvelope,
  type LedgerlyConfig,
  logger,
} from "@ledgerly/platform";
import { WORKER_BROKER, WORKER_POOL } from "./tokens.js";

type OutboxRow = {
  id: string;
  tenant_id: string;
  event_type: string;
  payload: unknown;
  attempts: number;
};
type DeliveryRow = {
  id: string;
  webhook_id: string;
  event_id: string;
  event_type: string;
  payload: unknown;
  destination: string;
  encrypted_secret: Buffer;
  secret_version: number;
  attempts: number;
};

@Injectable()
export class OutboxWorker
  implements OnApplicationBootstrap, OnApplicationShutdown
{
  private readonly owner = randomUUID();
  private readonly stop = new AbortController();
  private task: Promise<void> = Promise.resolve();

  public constructor(
    @Inject(WORKER_POOL) private readonly pool: Pool,
    @Inject(WORKER_BROKER) private readonly broker: EventBroker,
    @Inject("LEDGERLY_CONFIG") private readonly config: LedgerlyConfig,
  ) {}

  public onApplicationBootstrap(): void {
    this.task = this.run(this.stop.signal);
  }

  public async onApplicationShutdown(): Promise<void> {
    this.stop.abort();
    await this.task;
    await Promise.all([this.broker.close(), this.pool.end()]);
  }

  public async publishBatch(limit = 50): Promise<number> {
    const client = await this.pool.connect();
    let rows: OutboxRow[];
    try {
      await client.query("BEGIN");
      const claimed = await client.query<OutboxRow>(
        "SELECT id, tenant_id, event_type, payload, attempts FROM outbox_events WHERE published_at IS NULL AND dead_at IS NULL AND next_attempt_at <= now() AND (leased_until IS NULL OR leased_until < now()) ORDER BY created_at, id FOR UPDATE SKIP LOCKED LIMIT $1",
        [Math.min(Math.max(limit, 1), 100)],
      );
      rows = claimed.rows;
      for (const row of rows) {
        await client.query(
          "UPDATE outbox_events SET lease_owner = $2, leased_until = now() + interval '30 seconds', attempts = attempts + 1 WHERE id = $1",
          [row.id, this.owner],
        );
        row.attempts += 1;
      }
      await client.query("COMMIT");
    } catch (error) {
      await client.query("ROLLBACK").catch(() => undefined);
      throw error;
    } finally {
      client.release();
    }

    for (const row of rows) {
      const event: EventEnvelope = {
        id: row.id,
        tenantId: row.tenant_id,
        type: row.event_type,
        schemaVersion: 1,
        payload: row.payload,
      };
      try {
        await this.broker.publish(event);
        const publishClient = await this.pool.connect();
        try {
          await publishClient.query("BEGIN");
          await publishClient.query(
            "INSERT INTO webhook_deliveries (tenant_id,webhook_id, outbox_event_id) SELECT tenant_id,id, $2 FROM webhooks WHERE tenant_id = $1 AND enabled = true AND (events @> ARRAY[$3]::text[] OR events @> ARRAY['*']::text[]) ON CONFLICT (webhook_id, outbox_event_id) DO NOTHING",
            [row.tenant_id, row.id, row.event_type],
          );
          await publishClient.query(
            "UPDATE outbox_events SET published_at = now(), lease_owner = NULL, leased_until = NULL WHERE id = $1 AND lease_owner = $2",
            [row.id, this.owner],
          );
          await publishClient.query("COMMIT");
        } catch (error) {
          await publishClient.query("ROLLBACK").catch(() => undefined);
          throw error;
        } finally {
          publishClient.release();
        }
      } catch {
        if (row.attempts >= 10) {
          await this.pool.query(
            "UPDATE outbox_events SET dead_at = now(), lease_owner = NULL, leased_until = NULL WHERE id = $1 AND lease_owner = $2",
            [row.id, this.owner],
          );
        } else {
          const waitMs = Math.min(
            300_000,
            1_000 * 2 ** Math.min(row.attempts - 1, 8) +
              Math.floor(Math.random() * 1_000),
          );
          await this.pool.query(
            "UPDATE outbox_events SET next_attempt_at = now() + ($3::text || ' milliseconds')::interval, lease_owner = NULL, leased_until = NULL WHERE id = $1 AND lease_owner = $2",
            [row.id, this.owner, waitMs],
          );
        }
      }
    }
    return rows.length;
  }

  public async deliverWebhookBatch(limit = 25): Promise<number> {
    const client = await this.pool.connect();
    let rows: DeliveryRow[];
    try {
      await client.query("BEGIN");
      const claimed = await client.query<DeliveryRow>(
        "SELECT d.id, d.webhook_id, d.outbox_event_id AS event_id, o.event_type, o.payload, w.destination, w.encrypted_secret, w.secret_version, d.attempts FROM webhook_deliveries d JOIN webhooks w ON w.id = d.webhook_id JOIN outbox_events o ON o.id = d.outbox_event_id WHERE d.delivered_at IS NULL AND d.dead_at IS NULL AND d.next_attempt_at <= now() AND w.enabled = true AND (d.leased_until IS NULL OR d.leased_until < now()) ORDER BY d.next_attempt_at, d.id FOR UPDATE OF d SKIP LOCKED LIMIT $1",
        [Math.min(Math.max(limit, 1), 50)],
      );
      rows = claimed.rows;
      for (const row of rows) {
        await client.query(
          "UPDATE webhook_deliveries SET lease_owner = $2, leased_until = now() + interval '30 seconds', attempts = attempts + 1 WHERE id = $1",
          [row.id, this.owner],
        );
        row.attempts += 1;
      }
      await client.query("COMMIT");
    } catch (error) {
      await client.query("ROLLBACK").catch(() => undefined);
      throw error;
    } finally {
      client.release();
    }

    for (const row of rows) {
      try {
        const secret = decryptWebhookSecret(
          row.encrypted_secret,
          Buffer.from(this.config.WEBHOOK_KEY, "base64"),
        );
        const payload = JSON.stringify({
          id: row.event_id,
          type: row.event_type,
          data: row.payload,
        });
        const signature = signWebhookPayload(secret, payload);
        const status = await postWebhook(
          row.destination,
          {
            "content-type": "application/json",
            "x-ledgerly-event-id": row.event_id,
            "x-ledgerly-signature": "sha256=" + signature,
            "x-ledgerly-secret-version": String(row.secret_version),
          },
          payload,
        );
        if (status < 200 || status >= 300) throw Error("Delivery rejected");
        await this.pool.query(
          "UPDATE webhook_deliveries SET delivered_at = now(), lease_owner = NULL, leased_until = NULL, last_error = NULL WHERE id = $1 AND lease_owner = $2",
          [row.id, this.owner],
        );
      } catch {
        const message = "Webhook delivery failed";
        if (row.attempts >= 10) {
          await this.pool.query(
            "UPDATE webhook_deliveries SET dead_at = now(), last_error = $3, lease_owner = NULL, leased_until = NULL WHERE id = $1 AND lease_owner = $2",
            [row.id, this.owner, message],
          );
        } else {
          const waitMs = Math.min(
            300_000,
            1_000 * 2 ** Math.min(row.attempts - 1, 8) +
              Math.floor(Math.random() * 1_000),
          );
          await this.pool.query(
            "UPDATE webhook_deliveries SET next_attempt_at = now() + ($3::text || ' milliseconds')::interval, last_error = $4, lease_owner = NULL, leased_until = NULL WHERE id = $1 AND lease_owner = $2",
            [row.id, this.owner, waitMs, message],
          );
        }
      }
    }
    return rows.length;
  }

  private async run(signal: AbortSignal): Promise<void> {
    while (!signal.aborted) {
      try {
        const published = await this.publishBatch(1);
        if (signal.aborted) break;
        const delivered = await this.deliverWebhookBatch(1);
        if (published || delivered) continue;
      } catch {
        logger.error("worker iteration failed");
      }
      await delay(500, undefined, { signal }).catch(() => undefined);
    }
  }
}
