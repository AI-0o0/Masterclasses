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
  append(
    event: Readonly<{ id: string; type: string; payload: Transfer }>,
  ): Promise<void>;
}

export class TransferService {
  public constructor(
    private readonly repository: TransferRepository,
    private readonly outbox: Outbox,
  ) {}

  public async execute(
    command: TransferCommand,
  ): Promise<{ transfer: Transfer; replayed: boolean }> {
    if (command.amountMinor <= 0n) throw new Error("amount must be positive");
    const existing = await this.repository.findByKey(
      command.tenantId,
      command.idempotencyKey,
    );
    if (existing) return { transfer: existing, replayed: true };
    const transfer: Transfer = {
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

export class MemoryTransferRepository implements TransferRepository {
  private readonly transfers = new Map<string, Transfer>();
  public async findByKey(
    tenantId: string,
    key: string,
  ): Promise<Transfer | undefined> {
    return this.transfers.get(tenantId + ":" + key);
  }
  public async insert(transfer: Transfer): Promise<void> {
    this.transfers.set(
      transfer.tenantId + ":" + transfer.idempotencyKey,
      transfer,
    );
  }
}

export class MemoryOutbox implements Outbox {
  public readonly events: Array<
    Readonly<{ id: string; type: string; payload: Transfer }>
  > = [];
  public async append(
    event: Readonly<{ id: string; type: string; payload: Transfer }>,
  ): Promise<void> {
    this.events.push(event);
  }
}
