import type { DomainEvent } from "./messaging.js";
export declare class TransferListener {
    readonly seen: DomainEvent[];
    handle(event: DomainEvent): void;
}
