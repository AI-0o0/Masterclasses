/* global describe, test, expect, afterEach */
import "reflect-metadata";
import request from "supertest";
import { Test } from "@nestjs/testing";
import { AppModule } from "../dist/app.module.js";
import { JwtGuard } from "../dist/authorization.js";
import {
  DATABASE_POOL,
  EVENT_BROKER,
  LEDGERLY_CONFIG,
  TRANSFER_USE_CASE,
} from "../dist/tokens.js";

describe("Ledgerly HTTP composition", () => {
  let app;
  const principal = {
    userId: "00000000-0000-4000-8000-000000000003",
    tenantId: "00000000-0000-4000-8000-000000000004",
    role: "operator",
  };

  afterEach(async () => {
    await app?.close();
  });

  test("requires idempotency and delegates a validated transfer", async () => {
    let command;
    const transfer = {
      execute: async (value) => {
        command = value;
        return {
          transferId: value.transferId,
          tenantId: value.tenantId,
          currency: value.currency,
          amountMinor: value.amountMinor.toString(),
          postings: [],
          replayed: false,
        };
      },
    };
    const module = await Test.createTestingModule({ imports: [AppModule] })
      .overrideProvider(LEDGERLY_CONFIG)
      .useValue({
        NODE_ENV: "test",
        PORT: 3000,
        DATABASE_URL: "postgres://test",
        NATS_URL: "nats://test",
        JWT_SECRET: "x".repeat(32),
        WEBHOOK_KEY: Buffer.alloc(32).toString("base64"),
      })
      .overrideProvider(DATABASE_POOL)
      .useValue({
        query: async () => ({ rows: [] }),
        end: async () => undefined,
      })
      .overrideProvider(EVENT_BROKER)
      .useValue({
        checkReady: async () => undefined,
        close: async () => undefined,
      })
      .overrideProvider(TRANSFER_USE_CASE)
      .useValue(transfer)
      .overrideGuard(JwtGuard)
      .useValue({
        canActivate: (context) => {
          context.switchToHttp().getRequest().user = principal;
          return true;
        },
      })
      .compile();
    app = module.createNestApplication();
    await app.init();
    const body = {
      fromAccountId: "00000000-0000-4000-8000-000000000001",
      toAccountId: "00000000-0000-4000-8000-000000000002",
      currency: "USD",
      amountMinor: "9007199254740993",
    };
    await request(app.getHttpServer())
      .post("/v1/transfers")
      .set("authorization", "Bearer test")
      .send(body)
      .expect(400);
    await request(app.getHttpServer())
      .post("/v1/transfers")
      .set("authorization", "Bearer test")
      .set("Idempotency-Key", "transfer-key-001")
      .send(body)
      .expect(201);
    expect(command.amountMinor).toBe(9007199254740993n);
    expect(command.tenantId).toBe(principal.tenantId);
  });

  test("serves health without a database round trip", async () => {
    const module = await Test.createTestingModule({ imports: [AppModule] })
      .overrideProvider(LEDGERLY_CONFIG)
      .useValue({
        NODE_ENV: "test",
        PORT: 3000,
        DATABASE_URL: "postgres://test",
        NATS_URL: "nats://test",
        JWT_SECRET: "x".repeat(32),
        WEBHOOK_KEY: Buffer.alloc(32).toString("base64"),
      })
      .overrideProvider(DATABASE_POOL)
      .useValue({
        query: async () => ({ rows: [] }),
        end: async () => undefined,
      })
      .overrideProvider(EVENT_BROKER)
      .useValue({
        checkReady: async () => undefined,
        close: async () => undefined,
      })
      .overrideProvider(TRANSFER_USE_CASE)
      .useValue({ execute: async () => ({}) })
      .overrideGuard(JwtGuard)
      .useValue({ canActivate: () => true })
      .compile();
    app = module.createNestApplication();
    await app.init();
    await request(app.getHttpServer())
      .get("/health")
      .expect(200)
      .expect({ status: "ok" });
  });
});
