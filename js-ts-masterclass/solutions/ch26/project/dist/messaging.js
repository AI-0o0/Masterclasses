var __decorate = (this && this.__decorate) || function (decorators, target, key, desc) {
    var c = arguments.length, r = c < 3 ? target : desc === null ? desc = Object.getOwnPropertyDescriptor(target, key) : desc, d;
    if (typeof Reflect === "object" && typeof Reflect.decorate === "function") r = Reflect.decorate(decorators, target, key, desc);
    else for (var i = decorators.length - 1; i >= 0; i--) if (d = decorators[i]) r = (c < 3 ? d(r) : c > 3 ? d(target, key, r) : d(target, key)) || r;
    return c > 3 && r && Object.defineProperty(target, key, r), r;
};
var __metadata = (this && this.__metadata) || function (k, v) {
    if (typeof Reflect === "object" && typeof Reflect.metadata === "function") return Reflect.metadata(k, v);
};
import { Injectable } from "@nestjs/common";
import { EventEmitter2 } from "@nestjs/event-emitter";
import { jetstream } from "@nats-io/jetstream";
let LocalEventPublisher = class LocalEventPublisher {
    events;
    constructor(events) {
        this.events = events;
    }
    publish(event) {
        return this.events.emit(event.type, event);
    }
};
LocalEventPublisher = __decorate([
    Injectable(),
    __metadata("design:paramtypes", [EventEmitter2])
], LocalEventPublisher);
export { LocalEventPublisher };
let MemoryBroker = class MemoryBroker {
    published = [];
    ids = new Set();
    async publish(event) {
        if (this.ids.has(event.id))
            return;
        this.ids.add(event.id);
        this.published.push(event);
    }
};
MemoryBroker = __decorate([
    Injectable()
], MemoryBroker);
export { MemoryBroker };
export class JetStreamBroker {
    client;
    constructor(client) {
        this.client = client;
    }
    async publish(event) {
        await this.client.publish("ledgerly.events." + event.type, new TextEncoder().encode(JSON.stringify(event)), { msgID: event.id });
    }
}
export function createJetStreamBroker(connection) {
    return new JetStreamBroker(jetstream(connection));
}
//# sourceMappingURL=messaging.js.map