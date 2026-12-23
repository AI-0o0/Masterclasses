export type TransferSummary = Readonly<{
  transferId: string;
  tenantId: string;
  amountMinor: string;
  currency: string;
}>;

export interface TransferReadModel {
  findById(
    tenantId: string,
    transferId: string,
  ): Promise<TransferSummary | undefined>;
}

/** Query-side handler. It returns a projection and performs no state mutation. */
export class GetTransferSummary {
  public constructor(private readonly readModel: TransferReadModel) {}

  public execute(
    tenantId: string,
    transferId: string,
  ): Promise<TransferSummary | undefined> {
    return this.readModel.findById(tenantId, transferId);
  }
}

export type TransferCommand = Readonly<{
  tenantId: string;
  fromAccountId: string;
  toAccountId: string;
  amountMinor: string;
  currency: string;
  idempotencyKey: string;
}>;

export interface TransferCommandPort {
  execute(command: TransferCommand): Promise<Readonly<{ transferId: string }>>;
}

/** A command handler is a useful seam; transaction and invariants stay in its use case. */
export class CreateTransfer {
  public constructor(private readonly transfers: TransferCommandPort) {}

  public execute(
    command: TransferCommand,
  ): Promise<Readonly<{ transferId: string }>> {
    return this.transfers.execute(command);
  }
}
