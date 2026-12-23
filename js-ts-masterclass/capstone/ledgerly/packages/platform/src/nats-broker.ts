import { jetstream, type JetStreamClient } from "@nats-io/jetstream";
import { connect, type NatsConnection } from "@nats-io/transport-node";

export interface EventEnvelope {
  readonly id: string;
  readonly tenantId: string;
  readonly type: string;
  readonly schemaVersion: number;
  readonly payload: unknown;
}

export interface EventBroker {
  publish(event: EventEnvelope): Promise<void>;
  checkReady(): Promise<void>;
  close(): Promise<void>;
}

export class JetStreamEventBroker implements EventBroker {
  public constructor(
    private readonly connection: NatsConnection,
    private readonly client: JetStreamClient,
  ) {}

  public async publish(event: EventEnvelope): Promise<void> {
    await this.client.publish(
      "ledgerly.events." + event.type,
      new TextEncoder().encode(JSON.stringify(event)),
      { msgID: event.id },
    );
  }

  public async close(): Promise<void> {
    await this.connection.drain();
  }

  public async checkReady(): Promise<void> {
    if (this.connection.isClosed()) throw new Error("NATS connection is closed");
    await this.connection.flush();
  }
}

export async function connectEventBroker(url: string): Promise<JetStreamEventBroker> {
  const connection = await connect({ servers: url });
  return new JetStreamEventBroker(connection, jetstream(connection));
}

export class MemoryEventBroker implements EventBroker {
  public readonly events: EventEnvelope[] = [];
  private readonly ids = new Set<string>();

  public async publish(event: EventEnvelope): Promise<void> {
    if (this.ids.has(event.id)) return;
    this.ids.add(event.id);
    this.events.push(event);
  }

  public async close(): Promise<void> {}

  public async checkReady(): Promise<void> {}
}
