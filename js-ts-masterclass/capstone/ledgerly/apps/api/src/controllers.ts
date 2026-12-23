import {
  BadRequestException,
  Body,
  Controller,
  Get,
  Headers,
  Inject,
  Param,
  Post,
  Query,
  Res,
  UseGuards,
} from "@nestjs/common";
import { ApiBearerAuth, ApiTags } from "@nestjs/swagger";
import { randomUUID } from "node:crypto";
import type { Response } from "express";
import type { Pool } from "pg";
import {
  accountRequestSchema,
  loginRequestSchema,
  registerRequestSchema,
  transferRequestSchema,
  webhookRequestSchema,
} from "@ledgerly/contracts";
import type { EventBroker, LedgerlyConfig } from "@ledgerly/platform";
import { registry } from "@ledgerly/platform";
import type { TransferUseCase } from "@ledgerly/domain";
import { AccountsService } from "./accounts.service.js";
import { AuthService } from "./auth.service.js";
import { CurrentPrincipal, JwtGuard, Roles, RolesGuard } from "./authorization.js";
import type { Principal } from "./auth.service.js";
import { DATABASE_POOL, EVENT_BROKER, LEDGERLY_CONFIG, TRANSFER_USE_CASE } from "./tokens.js";
import { WebhooksService } from "./webhooks.service.js";

function parseBody<T>(schema: { parse(value: unknown): T }, body: unknown): T {
  try {
    return schema.parse(body);
  } catch (error) {
    throw new BadRequestException(error instanceof Error ? error.message : "Invalid request body");
  }
}

@ApiTags("health")
@Controller()
export class HealthController {
  public constructor(
    @Inject(DATABASE_POOL) private readonly pool: Pool,
    @Inject(EVENT_BROKER) private readonly broker: EventBroker,
    @Inject(LEDGERLY_CONFIG) private readonly config: LedgerlyConfig,
  ) {}

  @Get("health")
  public health() {
    return { status: "ok" };
  }

  @Get("ready")
  public async ready() {
    await this.pool.query("SELECT 1");
    await this.broker.checkReady();
    return { status: "ready", environment: this.config.NODE_ENV };
  }

  @Get("metrics")
  public async metrics(@Res() response: Response) {
    response.type(registry.contentType).send(await registry.metrics());
  }
}

@ApiTags("auth")
@Controller("v1/auth")
export class AuthController {
  public constructor(private readonly auth: AuthService) {}

  @Post("register")
  public register(@Body() body: unknown) {
    return this.auth.register(parseBody(registerRequestSchema, body));
  }

  @Post("login")
  public login(@Body() body: unknown) {
    return this.auth.login(parseBody(loginRequestSchema, body));
  }

  @Post("refresh")
  public refresh(@Body() body: unknown) {
    if (typeof body !== "object" || body === null || !("refreshToken" in body) || typeof body.refreshToken !== "string") {
      throw new BadRequestException("refreshToken is required");
    }
    return this.auth.refresh(body.refreshToken);
  }
}

@ApiTags("accounts")
@ApiBearerAuth()
@Controller("v1/accounts")
@UseGuards(JwtGuard, RolesGuard)
export class AccountsController {
  public constructor(private readonly accounts: AccountsService) {}

  @Post()
  @Roles("admin", "operator", "customer")
  public create(@CurrentPrincipal() principal: Principal, @Body() body: unknown) {
    const input = parseBody(accountRequestSchema, body);
    if (principal.role === "customer" && principal.userId !== input.ownerId) {
      throw new BadRequestException("Customers can only create their own account");
    }
    if (input.fundingAmountMinor !== "0") {
      throw new BadRequestException("Funding requires a separately recorded external deposit");
    }
    return this.accounts.create(principal, input.ownerId, input.currency);
  }

  @Get(":id/balance")
  public balance(@CurrentPrincipal() principal: Principal, @Param("id") id: string) {
    return this.accounts.balance(principal, id);
  }

  @Get(":id/transactions")
  public transactions(
    @CurrentPrincipal() principal: Principal,
    @Param("id") id: string,
    @Query("cursor") cursor: string | undefined,
    @Query("limit") limit = "25",
  ) {
    const parsedLimit = Number(limit);
    if (!Number.isSafeInteger(parsedLimit)) throw new BadRequestException("limit must be an integer");
    return this.accounts.transactions(principal, id, cursor, parsedLimit);
  }

  @Get(":id")
  public get(@CurrentPrincipal() principal: Principal, @Param("id") id: string) {
    return this.accounts.get(principal, id);
  }
}

@ApiTags("transfers")
@ApiBearerAuth()
@Controller("v1/transfers")
@UseGuards(JwtGuard, RolesGuard)
export class TransfersController {
  public constructor(
    @Inject(TRANSFER_USE_CASE) private readonly transfer: TransferUseCase,
    @Inject(DATABASE_POOL) private readonly pool: Pool,
  ) {}

  @Post()
  @Roles("admin", "operator", "customer")
  public create(
    @CurrentPrincipal() principal: Principal,
    @Headers("idempotency-key") key: string | undefined,
    @Body() body: unknown,
  ) {
    if (key === undefined || key.length < 8 || key.length > 200) {
      throw new BadRequestException("Idempotency-Key must contain 8 to 200 characters");
    }
    const input = parseBody(transferRequestSchema, body);
    return this.transfer.execute({
      transferId: randomUUID(),
      tenantId: principal.tenantId,
      actorId: principal.userId,
      fromAccountId: input.fromAccountId,
      toAccountId: input.toAccountId,
      currency: input.currency,
      amountMinor: BigInt(input.amountMinor),
      route: "POST:/v1/transfers",
      idempotencyKey: key,
    });
  }

  @Get(":id")
  public async get(@CurrentPrincipal() principal: Principal, @Param("id") id: string) {
    const transfer = await this.pool.query(
      "SELECT id, tenant_id, currency, amount_minor::text, status, created_at FROM transfers WHERE tenant_id = $1 AND id = $2",
      [principal.tenantId, id],
    );
    const row = transfer.rows[0];
    if (row === undefined) throw new BadRequestException("Transfer not found");
    return row;
  }
}

@ApiTags("webhooks")
@ApiBearerAuth()
@Controller("v1/webhooks")
@UseGuards(JwtGuard, RolesGuard)
export class WebhooksController {
  public constructor(private readonly webhooks: WebhooksService) {}

  @Post()
  @Roles("admin", "operator")
  public create(@CurrentPrincipal() principal: Principal, @Body() body: unknown) {
    const input = parseBody(webhookRequestSchema, body);
    return this.webhooks.create(principal, input.destination, input.events, input.secret);
  }
}

@ApiTags("audit")
@ApiBearerAuth()
@Controller("v1/audit-logs")
@UseGuards(JwtGuard, RolesGuard)
export class AuditController {
  public constructor(@Inject(DATABASE_POOL) private readonly pool: Pool) {}

  @Get()
  @Roles("admin", "auditor")
  public async list(@CurrentPrincipal() principal: Principal, @Query("limit") limit = "50") {
    const parsed = Number(limit);
    if (!Number.isSafeInteger(parsed) || parsed < 1 || parsed > 100) {
      throw new BadRequestException("limit must be from 1 to 100");
    }
    const result = await this.pool.query(
      "SELECT id, actor_id, action, subject_id, metadata, created_at FROM audit_logs WHERE tenant_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2",
      [principal.tenantId, parsed],
    );
    return { items: result.rows };
  }
}
