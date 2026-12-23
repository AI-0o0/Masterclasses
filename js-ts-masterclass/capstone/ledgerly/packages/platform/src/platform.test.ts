import assert from "node:assert/strict";
import test from "node:test";
import { MemoryEventBroker } from "./nats-broker.js";
import {
  currentRequestContext,
  runWithRequestContext,
} from "./request-context.js";

test("memory broker deduplicates stable event IDs", async () => {
  const broker = new MemoryEventBroker();
  const event = {
    id: "evt-1",
    tenantId: "tenant-a",
    type: "transfer.created",
    schemaVersion: 1,
    payload: {},
  };
  await broker.publish(event);
  await broker.publish(event);
  assert.equal(broker.events.length, 1);
});

test("request context follows asynchronous continuations", async () => {
  await runWithRequestContext(
    { requestId: "req-7", tenantId: "tenant-a" },
    async () => {
      await Promise.resolve();
      assert.deepEqual(currentRequestContext(), {
        requestId: "req-7",
        tenantId: "tenant-a",
      });
    },
  );
});
