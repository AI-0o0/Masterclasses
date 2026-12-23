import { Injectable } from "@nestjs/common";
import { EventEmitter2 } from "@nestjs/event-emitter";
import { jetstream, type JetStreamClient } from "@nats-io/jetstream";
import type { NatsConnection } from "@nats-io/transport-node";

export type TransferCreated = Readonly<{
  id: string;
  tenantId: string;
  amountMinor: string;
}>;
export type DomainEvent = Readonly<{
  id: string;
  type: "transfer.created";
  payload: TransferCreated;
}>;

export interface Broker {
  publish(event: DomainEvent): Promise<void>;
}

@Injectable()
export class LocalEventPublisher {
  public constructor(private readonly events: EventEmitter2) {}
  public publish(event: DomainEvent): boolean {
    return this.events.emit(event.type, event);
  }
}

@Injectable()
export class MemoryBroker implements Broker {
  public readonly published: DomainEvent[] = [];
  private readonly ids = new Set<string>();
  public async publish(event: DomainEvent): Promise<void> {
    if (this.ids.has(event.id)) return;
    this.ids.add(event.id);
    this.published.push(event);
  }
}

export class JetStreamBroker implements Broker {
  public constructor(private readonly client: JetStreamClient) {}
  public async publish(event: DomainEvent): Promise<void> {
    await this.client.publish(
      "ledgerly.events." + event.type,
      new TextEncoder().encode(JSON.stringify(event)),
      { msgID: event.id },
    );
  }
}

export function createJetStreamBroker(
  connection: NatsConnection,
): JetStreamBroker {
  return new JetStreamBroker(jetstream(connection));
}
