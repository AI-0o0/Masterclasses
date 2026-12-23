export class TransferService {
    repository;
    outbox;
    constructor(repository, outbox) {
        this.repository = repository;
        this.outbox = outbox;
    }
    async execute(command) {
        if (command.amountMinor <= 0n)
            throw new Error("amount must be positive");
        const existing = await this.repository.findByKey(command.tenantId, command.idempotencyKey);
        if (existing)
            return { transfer: existing, replayed: true };
        const transfer = {
            id: "transfer-1",
            tenantId: command.tenantId,
            idempotencyKey: command.idempotencyKey,
            amountMinor: command.amountMinor,
        };
        await this.repository.insert(transfer);
        await this.outbox.append({
            id: transfer.id,
            type: "transfer.created",
            payload: transfer,
        });
        return { transfer, replayed: false };
    }
}
export class MemoryTransferRepository {
    transfers = new Map();
    async findByKey(tenantId, key) {
        return this.transfers.get(tenantId + ":" + key);
    }
    async insert(transfer) {
        this.transfers.set(transfer.tenantId + ":" + transfer.idempotencyKey, transfer);
    }
}
export class MemoryOutbox {
    events = [];
    async append(event) {
        this.events.push(event);
    }
}
//# sourceMappingURL=domain.js.map