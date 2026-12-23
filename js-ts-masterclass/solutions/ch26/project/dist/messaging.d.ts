import { EventEmitter2 } from "@nestjs/event-emitter";
import { type JetStreamClient } from "@nats-io/jetstream";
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
export declare class LocalEventPublisher {
    private readonly events;
    constructor(events: EventEmitter2);
    publish(event: DomainEvent): boolean;
}
export declare class MemoryBroker implements Broker {
    readonly published: DomainEvent[];
    private readonly ids;
    publish(event: DomainEvent): Promise<void>;
}
export declare class JetStreamBroker implements Broker {
    private readonly client;
    constructor(client: JetStreamClient);
    publish(event: DomainEvent): Promise<void>;
}
export declare function createJetStreamBroker(connection: NatsConnection): JetStreamBroker;
