import assert from "node:assert/strict";
import test from "node:test";
import { addMoney, createMoney, serializeMoney } from "./money.js";
import { createTransferPostings, isBalanced } from "./ledger.js";
import { TransferUseCase } from "./transfer.js";
import { subtractMoney, MAX_MINOR_UNITS } from "./money.js";

test("application delegates a balanced pair exactly once after validation", async () => {
  let calls = 0;
  const service = new TransferUseCase({
    async executeAtomic(cmd, pair) {
      calls++;
      assert.ok(isBalanced(pair));
      return {
        ...cmd,
        amountMinor: cmd.amountMinor.toString(),
        replayed: false,
      };
    },
  });
  const command = {
    tenantId: "org",
    actorId: "user",
    transferId: "transfer",
    route: "post",
    idempotencyKey: "request",
    fromAccountId: "a",
    toAccountId: "b",
    currency: "USD" as const,
    amountMinor: 1n,
  };
  await assert.rejects(service.execute({ ...command, idempotencyKey: "" }));
  await assert.rejects(service.execute({ ...command, toAccountId: "a" }));
  await assert.rejects(service.execute({ ...command, amountMinor: 0n }));
  assert.equal((await service.execute(command)).amountMinor, "1");
  assert.equal(calls, 1);
  assert.throws(
    () =>
      subtractMoney(
        createMoney(-MAX_MINOR_UNITS, "USD"),
        createMoney(1n, "USD"),
      ),
    RangeError,
  );
  assert.throws(() =>
    subtractMoney(createMoney(1n, "USD"), createMoney(1n, "GBP")),
  );
});

test("Money uses checked bigint arithmetic and string serialization", () => {
  for (let amount = -10_000n; amount <= 10_000n; amount += 37n) {
    const left = createMoney(amount, "USD");
    const right = createMoney(1n, "USD");
    assert.equal(addMoney(left, right).minor, amount + 1n);
    assert.equal(
      JSON.stringify(serializeMoney(left)),
      JSON.stringify({ minor: amount.toString(), currency: "USD" }),
    );
  }
  assert.throws(
    () => addMoney(createMoney(1n, "USD"), createMoney(1n, "EUR")),
    /Currency mismatch/,
  );
  assert.throws(
    () => createMoney(9_000_000_000_000_000_001n, "USD"),
    RangeError,
  );
});

test("each transfer has one equal debit and credit", () => {
  for (let amount = 1n; amount < 1_000n; amount += 1n) {
    const postings = createTransferPostings({
      transferId: "tr-" + amount,
      tenantId: "tenant-a",
      fromAccountId: "account-a",
      toAccountId: "account-b",
      amount: createMoney(amount, "USD"),
    });
    assert.equal(postings.length, 2);
    assert.equal(postings[0]?.side, "debit");
    assert.equal(postings[1]?.side, "credit");
    assert.equal(isBalanced(postings), true);
  }
});
