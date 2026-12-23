import { Module } from "@nestjs/common";
import { ScheduleModule } from "@nestjs/schedule";
import { Pool } from "pg";
import {
  connectEventBroker,
  parseConfig,
  type LedgerlyConfig,
} from "@ledgerly/platform";
import { OutboxWorker } from "./outbox.worker.js";
import { ReconciliationSchedule } from "./scheduler.js";
import { ReconciliationService } from "./reconciliation.service.js";
import { WORKER_BROKER, WORKER_POOL } from "./tokens.js";
const CONFIG = Symbol("CONFIG");

@Module({
  imports: [ScheduleModule.forRoot()],
  providers: [
    {
      provide: CONFIG,
      useFactory: (): LedgerlyConfig =>
        parseConfig({
          ...process.env,
          JWT_SECRET: "unused-by-worker".repeat(3),
        }),
    },
    {
      provide: WORKER_POOL,
      useFactory: (config: LedgerlyConfig) =>
        new Pool({
          connectionString: config.DATABASE_URL,
          max: 5,
          connectionTimeoutMillis: 2000,
          statement_timeout: 20000,
        }).on("error", () => console.error("idle database connection lost")),
      inject: [CONFIG],
    },
    {
      provide: WORKER_BROKER,
      useFactory: (config: LedgerlyConfig) =>
        connectEventBroker(config.NATS_URL),
      inject: [CONFIG],
    },
    {
      provide: "LEDGERLY_CONFIG",
      useFactory: (config: LedgerlyConfig) => config,
      inject: [CONFIG],
    },
    ReconciliationService,
    ReconciliationSchedule,
    OutboxWorker,
  ],
})
export class WorkerModule {}
