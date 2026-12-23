import {
  BadRequestException,
  NotFoundException,
  ServiceUnavailableException,
  ParseUUIDPipe,
  ConflictException,
  UnprocessableEntityException,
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
import { ApiBearerAuth, ApiTags, ApiHeader, ApiBody } from "@nestjs/swagger";
import { z } from "zod";
import { TransferFailure } from "@ledgerly/domain";
import { transferCounter } from "@ledgerly/platform";
const refreshSchema = z.strictObject({ refreshToken: z.string().length(64) });
function contract(schema: z.ZodType) {
  return ApiBody({
    schema: z.toJSONSchema(schema, {
      target: "openapi-3.0",
      io: "input",
    }) as object,
  });
}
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
import {
  CurrentPrincipal,
  JwtGuard,
  Roles,
  RolesGuard,
} from "./authorization.js";
import type { Principal } from "./auth.service.js";
import {
  DATABASE_POOL,
  EVENT_BROKER,
  LEDGERLY_CONFIG,
  TRANSFER_USE_CASE,
} from "./tokens.js";
import { WebhooksService } from "./webhooks.service.js";

function parseBody<T>(schema: { parse(value: unknown): T }, body: unknown): T {
  try {
    return schema.parse(body);
  } catch {
    throw new BadRequestException("Invalid request body");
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
    try {
      await Promise.all([
        this.pool.query("SELECT 1 FROM accounts LIMIT 1"),
        this.broker.checkReady(),
      ]);
    } catch {
      throw new ServiceUnavailableException("not ready");
    }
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
  @contract(registerRequestSchema)
  public register(@Body() body: unknown) {
    return this.auth.register(parseBody(registerRequestSchema, body));
  }

  @Post("login")
  @contract(loginRequestSchema)
  public login(@Body() body: unknown) {
    return this.auth.login(parseBody(loginRequestSchema, body));
  }

  @Post("refresh")
  @contract(refreshSchema)
  public refresh(@Body() body: unknown) {
    return this.auth.refresh(parseBody(refreshSchema, body).refreshToken);
  }
}

@ApiTags("accounts")
@ApiBearerAuth()
@Controller("v1/accounts")
@UseGuards(JwtGuard, RolesGuard)
export class AccountsController {
  public constructor(private readonly accounts: AccountsService) {}

  @Post()
  @contract(accountRequestSchema)
  @Roles("admin", "operator", "customer")
  public create(
    @CurrentPrincipal() principal: Principal,
    @Body() body: unknown,
  ) {
    const input = parseBody(accountRequestSchema, body);
    if (principal.role === "customer" && principal.userId !== input.ownerId) {
      throw new BadRequestException(
        "Customers can only create their own account",
      );
    }
    if (input.fundingAmountMinor !== "0") {
      throw new BadRequestException(
        "Funding requires a separately recorded external deposit",
      );
    }
    return this.accounts.create(principal, input.ownerId, input.currency);
  }

  @Get(":id/balance")
  public balance(
    @CurrentPrincipal() principal: Principal,
    @Param("id", ParseUUIDPipe) id: string,
  ) {
    return this.accounts.balance(principal, id);
  }

  @Get(":id/transactions")
  public transactions(
    @CurrentPrincipal() principal: Principal,
    @Param("id", ParseUUIDPipe) id: string,
    @Query("cursor") cursor: string | undefined,
    @Query("limit") limit = "25",
  ) {
    const parsedLimit = Number(limit);
    if (
      !Number.isSafeInteger(parsedLimit) ||
      parsedLimit < 1 ||
      parsedLimit > 100
    )
      throw new BadRequestException("limit must be 1-100");
    return this.accounts.transactions(principal, id, cursor, parsedLimit);
  }

  @Get(":id")
  public get(
    @CurrentPrincipal() principal: Principal,
    @Param("id", ParseUUIDPipe) id: string,
  ) {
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
  @contract(transferRequestSchema)
  @ApiHeader({
    name: "Idempotency-Key",
    required: true,
    description: "8–200 characters; reuse only for the same request",
  })
  public async create(
    @CurrentPrincipal() principal: Principal,
    @Headers("idempotency-key") key: string | undefined,
    @Body() body: unknown,
  ) {
    if (key === undefined || key.length < 8 || key.length > 200) {
      throw new BadRequestException(
        "Idempotency-Key must contain 8 to 200 characters",
      );
    }
    const input = parseBody(transferRequestSchema, body);
    try {
      const result = await this.transfer.execute({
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
      transferCounter.inc({
        currency: input.currency,
        outcome: result.replayed ? "replayed" : "posted",
      });
      return {
        transferId: result.transferId,
        tenantId: result.tenantId,
        currency: result.currency,
        amountMinor: result.amountMinor,
      };
    } catch (error) {
      if (!(error instanceof TransferFailure)) throw error;
      transferCounter.inc({ currency: input.currency, outcome: "rejected" });
      if (error.reason === "conflict")
        throw new ConflictException(error.reason);
      if (error.reason === "not_found") throw new NotFoundException();
      throw new UnprocessableEntityException(error.reason);
    }
  }

  @Get(":id")
  public async get(
    @CurrentPrincipal() principal: Principal,
    @Param("id", ParseUUIDPipe) id: string,
  ) {
    const transfer = await this.pool.query(
      `SELECT id, tenant_id, currency, amount_minor::text, status, created_at FROM transfers t WHERE tenant_id = $1 AND id = $2 AND ($3 <> 'customer' OR EXISTS (SELECT 1 FROM accounts a WHERE a.tenant_id=t.tenant_id AND a.id IN (t.from_account_id,t.to_account_id) AND NOT a.is_system AND a.owner_id=$4))`,
      [principal.tenantId, id, principal.role, principal.userId],
    );
    const row = transfer.rows[0];
    if (row === undefined) throw new NotFoundException();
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
  @contract(webhookRequestSchema)
  public create(
    @CurrentPrincipal() principal: Principal,
    @Body() body: unknown,
  ) {
    const input = parseBody(webhookRequestSchema, body);
    return this.webhooks.create(
      principal,
      input.destination,
      input.events,
      input.secret,
    );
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
  public async list(
    @CurrentPrincipal() principal: Principal,
    @Query("limit") limit = "50",
  ) {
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
