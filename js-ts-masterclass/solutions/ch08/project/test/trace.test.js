import assert from "node:assert/strict";
import test from "node:test";
import { buildTrace, traceIoPhases, traceMicrotasks } from "../src/trace.js";

test("synchronous work completes before microtasks", async () => {
  assert.deepEqual(await traceMicrotasks(), [
    "stack:start",
    "stack:end",
    "microtask:promise",
    "microtask:queueMicrotask",
  ]);
});

test("immediate from I/O runs before timer from the same callback", async () => {
  assert.deepEqual(await traceIoPhases(), ["io:immediate", "io:timer"]);
});

test("complete trace preserves the two demonstrations", async () => {
  assert.deepEqual(await buildTrace(), [
    "stack:start",
    "stack:end",
    "microtask:promise",
    "microtask:queueMicrotask",
    "io:immediate",
    "io:timer",
  ]);
});
