import assert from "node:assert/strict";
import test from "node:test";
import { mapConcurrent, retry } from "../src/client.js";

test("mapConcurrent preserves input order and respects the limit", async () => {
  let active = 0;
  let maximum = 0;
  const result = await mapConcurrent([20, 1, 10], 2, async (delay, index) => {
    active += 1;
    maximum = Math.max(maximum, active);
    await new Promise((resolve) => setTimeout(resolve, delay));
    active -= 1;
    return index;
  });
  assert.deepEqual(result, [0, 1, 2]);
  assert.equal(maximum, 2);
});

test("mapConcurrent rejects an invalid limit and worker errors", async () => {
  await assert.rejects(
    mapConcurrent([1], 0, async (value) => value),
    RangeError,
  );
  await assert.rejects(
    mapConcurrent([1], 1, async () => {
      throw new Error("remote unavailable");
    }),
    /remote unavailable/,
  );
});

test("retry uses bounded attempts and injected sleep", async () => {
  let attempts = 0;
  const waits = [];
  const result = await retry(
    async () => {
      attempts += 1;
      if (attempts < 3) throw new Error("temporary");
      return "ok";
    },
    { attempts: 3, delayMs: 12, sleep: async (delay) => waits.push(delay) },
  );
  assert.equal(result, "ok");
  assert.equal(attempts, 3);
  assert.deepEqual(waits, [12, 12]);
});
