import { Injectable } from "@nestjs/common";
import { OnEvent } from "@nestjs/event-emitter";
import type { DomainEvent } from "./messaging.js";

@Injectable()
export class TransferListener {
  public readonly seen: DomainEvent[] = [];

  @OnEvent("transfer.created")
  public handle(event: DomainEvent): void {
    this.seen.push(event);
  }
}
