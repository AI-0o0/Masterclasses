import { test, expect } from "@jest/globals";
import { OutboxWorker } from "../dist/outbox.worker.js";
import {
  MemoryEventBroker,
  encryptWebhookSecret,
  decryptWebhookSecret,
  verifyWebhookSignature,
  signWebhookPayload,
  validateWebhookDestination,
} from "@ledgerly/platform";

test("protects the exact payload and opens only with the active key", async () => {
  const key = Buffer.alloc(32, 1);
  const sealed = encryptWebhookSecret("test secret", key);
  const secret = decryptWebhookSecret(sealed, key);
  expect(secret).toBe("test secret");
  expect(() => decryptWebhookSecret(sealed, Buffer.alloc(32, 2))).toThrow();
  const sig = signWebhookPayload(secret, "{}");
  expect(verifyWebhookSignature(secret, "{}", sig)).toBe(true);
  expect(verifyWebhookSignature(secret, "{ }", sig)).toBe(false);
  await expect(
    validateWebhookDestination("https://localhost/"),
  ).rejects.toThrow();
});
test("drain waits for the publisher and never claims another job", async () => {
  const started = Promise.withResolvers();
  const release = Promise.withResolvers();
  const steps = [];
  const worker = new OutboxWorker(
    { end: async () => steps.push("closed") },
    new MemoryEventBroker(),
    {},
  );
  worker.publishBatch = async () => {
    started.resolve();
    await release.promise;
    steps.push("published");
    return 1;
  };
  worker.deliverWebhookBatch = async () => {
    steps.push("claimed");
  };
  worker.onApplicationBootstrap();
  await started.promise;
  const stop = worker.onApplicationShutdown();
  expect(steps).toEqual([]);
  release.resolve();
  await stop;
  expect(steps).toEqual(["published", "closed"]);
});
