export type TransferCommand = Readonly<{
    tenantId: string;
    idempotencyKey: string;
    amountMinor: bigint;
}>;
export type Transfer = Readonly<{
    id: string;
    tenantId: string;
    idempotencyKey: string;
    amountMinor: bigint;
}>;
export interface TransferRepository {
    findByKey(tenantId: string, key: string): Promise<Transfer | undefined>;
    insert(transfer: Transfer): Promise<void>;
}
export interface Outbox {
    append(event: Readonly<{
        id: string;
        type: string;
        payload: Transfer;
    }>): Promise<void>;
}
export declare class TransferService {
    private readonly repository;
    private readonly outbox;
    constructor(repository: TransferRepository, outbox: Outbox);
    execute(command: TransferCommand): Promise<{
        transfer: Transfer;
        replayed: boolean;
    }>;
}
export declare class MemoryTransferRepository implements TransferRepository {
    private readonly transfers;
    findByKey(tenantId: string, key: string): Promise<Transfer | undefined>;
    insert(transfer: Transfer): Promise<void>;
}
export declare class MemoryOutbox implements Outbox {
    readonly events: Array<Readonly<{
        id: string;
        type: string;
        payload: Transfer;
    }>>;
    append(event: Readonly<{
        id: string;
        type: string;
        payload: Transfer;
    }>): Promise<void>;
}
