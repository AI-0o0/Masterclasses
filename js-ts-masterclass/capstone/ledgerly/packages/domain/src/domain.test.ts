import assert from "node:assert/strict";
import test from "node:test";
import { addMoney, createMoney, serializeMoney } from "./money.js";
import { createTransferPostings, isBalanced } from "./ledger.js";

test("Money uses checked bigint arithmetic and string serialization", () => {
  for (let amount = -10_000n; amount <= 10_000n; amount += 37n) {
    const left = createMoney(amount, "USD");
    const right = createMoney(1n, "USD");
    assert.equal(addMoney(left, right).minor, amount + 1n);
    assert.equal(JSON.stringify(serializeMoney(left)), JSON.stringify({ minor: amount.toString(), currency: "USD" }));
  }
  assert.throws(() => addMoney(createMoney(1n, "USD"), createMoney(1n, "EUR")), /Currency mismatch/);
  assert.throws(() => createMoney(9_000_000_000_000_000_001n, "USD"), RangeError);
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
