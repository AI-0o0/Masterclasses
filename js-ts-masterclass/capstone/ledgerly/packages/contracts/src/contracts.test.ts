import assert from "node:assert/strict";
import test from "node:test";
import { transferRequestSchema } from "./index.js";

test("transfer contract accepts decimal minor units as strings", () => {
  const result = transferRequestSchema.safeParse({
    fromAccountId: "00000000-0000-4000-8000-000000000001",
    toAccountId: "00000000-0000-4000-8000-000000000002",
    currency: "USD",
    amountMinor: "9007199254740993",
  });
  assert.equal(result.success, true);
});

test("transfer contract rejects extra properties and zero amounts", () => {
  const result = transferRequestSchema.safeParse({
    fromAccountId: "00000000-0000-4000-8000-000000000001",
    toAccountId: "00000000-0000-4000-8000-000000000002",
    currency: "USD",
    amountMinor: "0",
    ignored: true,
  });
  assert.equal(result.success, false);
});
