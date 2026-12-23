import { createTransferPostings, type Posting } from "./ledger.js";
import { createMoney, type Currency } from "./money.js";

export type TransferCommand = Readonly<{
  transferId: string;
  tenantId: string;
  fromAccountId: string;
  toAccountId: string;
  currency: Currency;
  amountMinor: bigint;
  route: string;
  idempotencyKey: string;
  actorId: string;
}>;

export type TransferResult = Readonly<{
  transferId: string;
  tenantId: string;
  currency: Currency;
  amountMinor: string;
  replayed: boolean;
}>;

export class TransferFailure extends Error {
  constructor(
    public readonly reason:
      | "not_found"
      | "conflict"
      | "invalid_amount"
      | "insufficient_funds"
      | "closed"
      | "currency_mismatch",
  ) {
    super(reason);
  }
}

export interface TransferStore {
  executeAtomic(
    command: TransferCommand,
    postings: readonly Posting[],
  ): Promise<TransferResult>;
}

export class TransferUseCase {
  public constructor(private readonly store: TransferStore) {}

  public async execute(command: TransferCommand): Promise<TransferResult> {
    if (!command.tenantId || !command.idempotencyKey || !command.route) {
      throw new Error("Tenant, route, and idempotency key are required");
    }
    const amount = createMoney(command.amountMinor, command.currency);
    const postings = createTransferPostings({ ...command, amount });
    return this.store.executeAtomic(command, postings);
  }
}
