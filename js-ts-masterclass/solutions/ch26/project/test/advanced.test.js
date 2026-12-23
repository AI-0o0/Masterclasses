import "reflect-metadata";
/* global describe, test, expect */
import { Test } from "@nestjs/testing";
import request from "supertest";
import { VersioningType } from "@nestjs/common";
import { firstValueFrom, timer } from "rxjs";
import { map } from "rxjs/operators";
import { AppModule } from "../dist/app.module.js";
import { CACHE_PORT, MemoryCache } from "../dist/cache.js";
import { JOB_QUEUE, ReconciliationWorker } from "../dist/jobs.js";
import { LocalEventPublisher, MemoryBroker } from "../dist/messaging.js";
import { TimeoutInterceptor } from "../dist/interceptors.js";
import { TransferListener } from "../dist/listener.js";

describe("Nest advanced worker foundations", () => {
  test("delivers a local domain event to an event listener", async () => {
    const module = await Test.createTestingModule({
      imports: [AppModule],
    }).compile();
    const app = module.createNestApplication({ logger: false });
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

  test("deduplicates memory broker publishes", async () => {
    const broker = new MemoryBroker();
    const event = {
      id: "event-1",
      type: "transfer.created",
      payload: { id: "transfer-1", tenantId: "tenant-a", amountMinor: "250" },
    };
    await broker.publish(event);
    await broker.publish(event);
    expect(broker.published).toHaveLength(1);
  });

  test("overrides the queue port in the testing module", async () => {
    const enqueued = [];
    const fakeQueue = {
      enqueue: async (job) => {
        enqueued.push(job);
      },
      takeNext: async () => undefined,
    };
    const module = await Test.createTestingModule({ imports: [AppModule] })
      .overrideProvider(JOB_QUEUE)
      .useValue(fakeQueue)
      .compile();
    try {
      await module
        .get(ReconciliationWorker)
        .requestRun("tenant-a", "2026-12-23");
      expect(enqueued).toEqual([
        {
          id: "reconcile:tenant-a:2026-12-23",
          type: "reconcile",
          payload: { tenantId: "tenant-a", date: "2026-12-23" },
        },
      ]);
    } finally {
      await module.close();
    }
  });

  test("uses the cache port override and serves a versioned HTTP route", async () => {
    const values = new Map();
    const cache = {
      get: async (key) => values.get(key),
      set: async (key, value) => {
        values.set(key, value);
      },
      delete: async (key) => {
        values.delete(key);
      },
    };
    const module = await Test.createTestingModule({ imports: [AppModule] })
      .overrideProvider(CACHE_PORT)
      .useValue(cache)
      .compile();
    const app = module.createNestApplication({ logger: false });
    app.enableVersioning({ type: VersioningType.URI });
    app.use((request, _response, next) => {
      request.user = {
        tenantId: request.headers["x-test-tenant"] ?? "tenant-a",
      };
      next();
    });
    try {
      await app.init();
      const first = await request(app.getHttpServer())
        .get("/v1/reports/summary")
        .expect(200);
      const second = await request(app.getHttpServer())
        .get("/v1/reports/summary")
        .expect(200);
      const otherTenant = await request(app.getHttpServer())
        .get("/v1/reports/summary")
        .set("x-test-tenant", "tenant-b")
        .expect(200);
      expect(first.body).toEqual(second.body);
      expect(first.body.generated).toBe(1);
      expect(otherTenant.body.generated).toBe(2);
    } finally {
      await app.close();
    }
  });

  test("expires memory cache values at their TTL", async () => {
    const cache = new MemoryCache();
    const originalNow = Date.now;
    let now = 10_000;
    Date.now = () => now;
    try {
      await cache.set("tenant-a:report", { totalMinor: "2500" }, 500);
      expect(await cache.get("tenant-a:report")).toEqual({
        totalMinor: "2500",
      });
      now += 500;
      expect(await cache.get("tenant-a:report")).toBeUndefined();
    } finally {
      Date.now = originalNow;
    }
  });

  test("times out a handler observable that does not emit promptly", async () => {
    const interceptor = new TimeoutInterceptor();
    const context = {};
    const handler = { handle: () => timer(2_100).pipe(map(() => "late")) };
    await expect(
      firstValueFrom(interceptor.intercept(context, handler)),
    ).rejects.toMatchObject({
      name: "TimeoutError",
    });
  });

  test("stops new work and waits for active jobs idempotently", async () => {
    const worker = new ReconciliationWorker({
      enqueue: async () => undefined,
      takeNext: async () => undefined,
    });
    let release;
    const pending = new Promise((resolve) => {
      release = resolve;
    });
    const running = worker.execute(
      { id: "job-1", type: "test", payload: null },
      async () => pending,
    );
    const firstStop = worker.stop();
    const secondStop = worker.stop();
    let drained = false;
    void firstStop.then(() => {
      drained = true;
    });
    await Promise.resolve();
    expect(drained).toBe(false);
    await expect(
      worker.execute(
        { id: "job-2", type: "test", payload: null },
        async () => undefined,
      ),
    ).rejects.toThrow("Worker is stopping");
    release();
    await running;
    await expect(firstStop).resolves.toBeUndefined();
    await expect(secondStop).resolves.toBeUndefined();
  });
});
