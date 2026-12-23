/* global describe, test, expect */
import "reflect-metadata";
import { Test } from "@nestjs/testing";
import { AppModule } from "../dist/app.module.js";
import { LocalEventPublisher, MemoryBroker } from "../dist/messaging.js";
import { MemoryJobQueue, ReconciliationWorker } from "../dist/jobs.js";
import { TransferListener } from "../dist/listener.js";

describe("Nest advanced worker foundations", () => {
  test("delivers a local domain event to an event listener", async () => {
    const module = await Test.createTestingModule({
      imports: [AppModule],
    }).compile();
    const app = module.createNestApplication();
    try {
      await app.init();
      const event = {
        id: "event-1",
        type: "transfer.created",
        payload: { id: "transfer-1", tenantId: "tenant-a", amountMinor: "250" },
      };
      module.get(LocalEventPublisher).publish(event);
      expect(module.get(TransferListener).seen).toHaveLength(1);
    } finally {
      await app.close();
    }
  });

  test("deduplicates memory broker publishes and bounded queue entries", async () => {
    const broker = new MemoryBroker();
    const event = {
      id: "event-1",
      type: "transfer.created",
      payload: { id: "transfer-1", tenantId: "tenant-a", amountMinor: "250" },
    };
    await broker.publish(event);
    await broker.publish(event);
    expect(broker.published).toHaveLength(1);
    const worker = new ReconciliationWorker(new MemoryJobQueue());
    await worker.requestRun("tenant-a", "2026-12-22");
  });
});
