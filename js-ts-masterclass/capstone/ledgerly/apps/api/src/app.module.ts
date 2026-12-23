import {
  Module,
  Inject,
  Injectable,
  type OnApplicationShutdown,
} from "@nestjs/common";
import { Pool } from "pg";
import type { Pool as PoolType } from "pg";
import { AccountsService } from "./accounts.service.js";
import { AuthService } from "./auth.service.js";
import {
  AuditController,
  AccountsController,
  AuthController,
  HealthController,
  TransfersController,
  WebhooksController,
} from "./controllers.js";
import { JwtGuard, RolesGuard } from "./authorization.js";
import { WebhooksService } from "./webhooks.service.js";
import {
  connectEventBroker,
  type EventBroker,
  parseConfig,
  type LedgerlyConfig,
  PgTransferStore,
} from "@ledgerly/platform";
import { TransferUseCase } from "@ledgerly/domain";
import {
  DATABASE_POOL,
  EVENT_BROKER,
  LEDGERLY_CONFIG,
  TRANSFER_USE_CASE,
} from "./tokens.js";

@Injectable()
class InfrastructureLifecycle implements OnApplicationShutdown {
  public constructor(
    @Inject(DATABASE_POOL) private readonly pool: PoolType,
    @Inject(EVENT_BROKER) private readonly broker: EventBroker,
  ) {}

  public async onApplicationShutdown(): Promise<void> {
    await Promise.all([this.broker.close(), this.pool.end()]);
  }
}

@Module({
  controllers: [
    HealthController,
    AuthController,
    AccountsController,
    TransfersController,
    WebhooksController,
    AuditController,
  ],
  providers: [
    {
      provide: LEDGERLY_CONFIG,
      useFactory: (): LedgerlyConfig => parseConfig(process.env),
    },
    {
      provide: DATABASE_POOL,
      useFactory: (config: LedgerlyConfig) =>
        new Pool({
          connectionString: config.DATABASE_URL,
          max: 10,
          connectionTimeoutMillis: 2_000,
          statement_timeout: 5000,
          lock_timeout: 3000,
        }).on("error", () => console.error("idle database connection lost")),
      inject: [LEDGERLY_CONFIG],
    },
    {
      provide: EVENT_BROKER,
      useFactory: (config: LedgerlyConfig) =>
        connectEventBroker(config.NATS_URL),
      inject: [LEDGERLY_CONFIG],
    },
    {
      provide: TRANSFER_USE_CASE,
      useFactory: (pool: PoolType) =>
        new TransferUseCase(new PgTransferStore(pool)),
      inject: [DATABASE_POOL],
    },
    {
      provide: AuthService,
      useFactory: (pool: PoolType, config: LedgerlyConfig) =>
        new AuthService(pool, config),
      inject: [DATABASE_POOL, LEDGERLY_CONFIG],
    },
    {
      provide: AccountsService,
      useFactory: (pool: PoolType) => new AccountsService(pool),
      inject: [DATABASE_POOL],
    },
    {
      provide: WebhooksService,
      useFactory: (pool: PoolType, config: LedgerlyConfig) =>
        new WebhooksService(pool, config),
      inject: [DATABASE_POOL, LEDGERLY_CONFIG],
    },
    JwtGuard,
    RolesGuard,
    InfrastructureLifecycle,
  ],
})
export class AppModule {}
