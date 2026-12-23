import assert from "node:assert/strict";
import test from "node:test";
import { createFixedWindowLimiter } from "../src/rate-limit.js";

test("limits each key independently and resets at the window boundary", () => {
  let now = 100;
  const limiter = createFixedWindowLimiter({
    limit: 2,
    windowMs: 25,
    now: () => now,
  });
  assert.equal(limiter.take("tenant-a"), true);
  assert.equal(limiter.take("tenant-a"), true);
  assert.equal(limiter.take("tenant-a"), false);
  assert.equal(limiter.take("tenant-b"), true);
  now = 125;
  assert.equal(limiter.take("tenant-a"), true);
});

test("rejects invalid configuration", () => {
  assert.throws(
    () => createFixedWindowLimiter({ limit: 0, windowMs: 10 }),
    RangeError,
  );
  assert.throws(
    () => createFixedWindowLimiter({ limit: 2, windowMs: 0 }),
    RangeError,
  );
});

test("clears an existing bucket and reports missing keys", () => {
  const limiter = createFixedWindowLimiter({ limit: 1, windowMs: 10 });
  assert.equal(limiter.take("tenant-a"), true);
  assert.equal(limiter.clear("tenant-a"), true);
  assert.equal(limiter.clear("tenant-a"), false);
  assert.equal(limiter.take("tenant-a"), true);
});

test("Node test runner fake timers control timeout callbacks", (context) => {
  context.mock.timers.enable({ apis: ["setTimeout"] });
  let fired = false;
  setTimeout(() => {
    fired = true;
  }, 20);
  context.mock.timers.tick(19);
  assert.equal(fired, false);
  context.mock.timers.tick(1);
  assert.equal(fired, true);
});
