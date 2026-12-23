import assert from "node:assert/strict";
import test from "node:test";
import {
  boundedLookups,
  recoverFailure,
  serviceDashboard,
  traceRecovery,
} from "./answers.js";

test("the next then sees the recovery value", async () => {
  assert.deepEqual(await traceRecovery(Promise.reject(new Error("offline"))), [
    "offline",
    "cached",
  ]);
  assert.deepEqual(await traceRecovery(Promise.resolve("fresh")), ["fresh"]);
});

test("await inside try observes rejection and returns the recovery value", async () => {
  assert.equal(await recoverFailure(async () => "saved"), "saved");
  assert.equal(
    await recoverFailure(async () => {
      throw new Error("ledger unavailable");
    }),
    "recovered: ledger unavailable",
  );
});

test("dashboard preserves every service result and its name", async () => {
  assert.deepEqual(
    await serviceDashboard([
      { name: "ledger", check: async () => "up" },
      {
        name: "quotes",
        check: () => {
          throw new Error("offline");
        },
      },
    ]),
    [
      { name: "ledger", status: "fulfilled", value: "up" },
      { name: "quotes", status: "rejected", error: "offline" },
    ],
  );
});

test("bounded lookup reference preserves order and caps simultaneous calls", async () => {
  let active = 0;
  let maximum = 0;
  const results = await boundedLookups([0, 1, 2, 3], 2, async (id) => {
    active += 1;
    maximum = Math.max(maximum, active);
    await new Promise((resolve) => setImmediate(resolve));
    active -= 1;
    return `pay-${id}`;
  });
  assert.deepEqual(results, ["pay-0", "pay-1", "pay-2", "pay-3"]);
  assert.equal(maximum, 2);
  await assert.rejects(boundedLookups([1], 0, assert.fail), RangeError);
  await assert.rejects(
    boundedLookups([1], 1, assert.fail, AbortSignal.abort()),
    { name: "AbortError" },
  );
  await assert.rejects(
    boundedLookups([1], 1, async () => {
      throw new Error("offline");
    }),
    /offline/,
  );
});
