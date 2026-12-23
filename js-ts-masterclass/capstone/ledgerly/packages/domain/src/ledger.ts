import { createMoney, type Currency, type Money } from "./money.js";

export type PostingSide = "debit" | "credit";
export type Posting = Readonly<{
  id: string;
  tenantId: string;
  transferId: string;
  accountId: string;
  currency: Currency;
  side: PostingSide;
  amount: Money;
}>;

export function createTransferPostings(input: {
  transferId: string;
  tenantId: string;
  fromAccountId: string;
  toAccountId: string;
  amount: Money;
}): readonly Posting[] {
  if (input.fromAccountId === input.toAccountId) {
    throw new Error("Transfer accounts must differ");
  }
  if (input.amount.minor <= 0n)
    throw new RangeError("Transfer amount must be positive");
  const debit: Posting = {
    id: input.transferId + ":debit",
    tenantId: input.tenantId,
    transferId: input.transferId,
    accountId: input.fromAccountId,
    currency: input.amount.currency,
    side: "debit",
    amount: createMoney(input.amount.minor, input.amount.currency),
  };
  const credit: Posting = {
    id: input.transferId + ":credit",
    tenantId: input.tenantId,
    transferId: input.transferId,
    accountId: input.toAccountId,
    currency: input.amount.currency,
    side: "credit",
    amount: createMoney(input.amount.minor, input.amount.currency),
  };
  return [debit, credit];
}

export function isBalanced(postings: readonly Posting[]): boolean {
  if (postings.length === 0) return false;
  const totals = new Map<Currency, { debit: bigint; credit: bigint }>();
  for (const posting of postings) {
    const total = totals.get(posting.currency) ?? { debit: 0n, credit: 0n };
    total[posting.side] += posting.amount.minor;
    totals.set(posting.currency, total);
  }
  return [...totals.values()].every((total) => total.debit === total.credit);
}
