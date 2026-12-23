# 24 · Nest: Data, Validation and Configuration

## Overview

Nest's class-based DTOs work with decorator-driven validation and transformation. Configuration should fail before the app accepts traffic, database clients should be providers with explicit lifecycle ownership, and repositories should return application-facing data rather than leak ORM rows. This chapter connects those concerns without hiding transaction boundaries behind controllers.

## Learning objectives

- Validate configuration at startup with a schema and inject parsed values.
- Explain why Nest commonly uses DTO classes with class-validator and class-transformer.
- Configure ValidationPipe whitelist, forbidNonWhitelisted, and transform behavior.
- Inject a Drizzle/PostgreSQL adapter through a token while keeping domain code independent.
- Pass transaction scope through application services and repositories.
- Map storage records to response DTOs and implement bounded cursor pagination.
- Compare a class DTO with a custom Zod pipe.


## Three boundaries, three different jobs

This chapter is really about three boundaries that beginners often merge into one vague idea called "validation". Keep them separate, because each one fails differently and each one is owned by a different layer.

| Boundary | Untrusted input | Where it is checked | Failure should look like |
| --- | --- | --- | --- |
| Startup configuration | Environment variables, always strings | Once, before listening | The process refuses to start |
| Request DTO | JSON body, query string, route parameters | A pipe, before the handler runs | `400` with field errors, handler never runs |
| Persistence | Rows, constraints, concurrent writers | Repository, transaction, database constraints | Rollback, conflict, or a mapped domain error |

Parse at the edge, then let inner code trust the parsed shape. A service re-checking `typeof title === "string"` in five places has no boundary; neither does a controller passing `any` to Prisma. Conversely, a DTO cannot enforce an invariant that depends on stored state, such as "enough balance" or "email not taken". Those need a transaction and a constraint, not another decorator. Validation asks "well formed", authorization asks "may this caller", invariants ask "legal given current state". Confusing them is how `isAdmin: true` becomes a privilege bug: well formed, but never the client's to set.

The running example is the chapter project (tenant-scoped notes, in-memory repository behind `NOTES_REPOSITORY`, Zod config, class DTO for `POST /v1/notes`), plus a transfer example where money makes transaction mistakes visible. Prisma, TypeORM, and Drizzle below are adapters behind that same token; the service should not change when the adapter does.

> **Rule of Thumb** If a check needs no database access and no caller identity, it probably belongs in the DTO or config schema. If it needs either one, it belongs in the service, inside the transaction that will act on the answer.


## Startup configuration fails fast

ConfigModule can call a validation function before dependent modules initialize. A schema parses environment strings and returns transformed values. The function should not open sockets. Keep a required production database URL and provide defaults only where a safe development default exists.

~~~mermaid
flowchart LR
  E[environment strings] --> V[Zod validate + transform]
  V -->|valid typed config| C[ConfigService]
  V -->|invalid| X[startup fails before listen]
~~~

### Predict the output 1

~~~js
const rawPort = "4300";
console.log(typeof rawPort, Number(rawPort));
~~~

<details><summary>Answer</summary>

string 4300. The environment variable remains a string until startup parsing transforms it.

</details>

### Predict the output 2

~~~js
const dto = { title: "  Reconciliation  " };
console.log(dto.title.trim());
~~~

<details><summary>Answer</summary>

Reconciliation. A class-transformer transform can normalize input before validators and handlers consume it.

</details>

### Predict the output 3

~~~js
const allowed = new Set(["title"]);
const inputKeys = ["title", "isAdmin"];
console.log(inputKeys.filter((key) => !allowed.has(key)).join(","));
~~~

<details><summary>Answer</summary>

isAdmin. With whitelist and forbidNonWhitelisted, an unknown property is rejected rather than silently passed to the handler.

</details>


### Configuration in depth: parse once, inject typed values

Environment variables are strings, or absent. Scattered interpretation is the bug: one module reads `PORT` with `Number(...)`, another compares `NODE_ENV === "prod"` (never true), a third treats `"false"` as truthy, as every non-empty string is. Parse once at startup into a typed object and inject it; after that, no other code reads `process.env`, because every direct read bypasses the schema.

The project wires this through `ConfigModule.forRoot({ isGlobal: true, validate: validateEnvironment })`. The returned parsed value replaces the raw one, so `PORT` arrives as `"4300"` and is stored as `4300`; a thrown error aborts initialization before `app.listen(...)`. A service that starts, passes liveness, then fails every request on a malformed `DATABASE_URL` is worse than one that never starts, because load balancers keep sending it work.

~~~ts
import { z } from "zod";

const envSchema = z
  .object({
    NODE_ENV: z.enum(["development", "test", "production"]).default("development"),
    PORT: z.coerce.number().int().min(1).max(65_535).default(3000),
    DATABASE_URL: z.url(),
    LOG_LEVEL: z.enum(["debug", "info", "warn", "error"]).default("info"),
  })
  .superRefine((env, ctx) => {
    if (env.NODE_ENV === "production" && env.DATABASE_URL.includes("localhost")) {
      ctx.addIssue({
        code: "custom",
        path: ["DATABASE_URL"],
        message: "production must not point at a localhost database",
      });
    }
  });

export type Env = z.infer<typeof envSchema>;

export function validateEnvironment(input: Record<string, unknown>): Env {
  return envSchema.parse(input);
}
~~~

Cross-field rules are why a schema beats scattered `if (!process.env.X) throw` checks: a flag that requires its API key, a pool size bounded by the database connection limit divided by replica count. The schema does not connect to anything; parsing is pure, so tests can call `validateEnvironment({})` with no infrastructure. Connectivity is a readiness concern, checked later and repeatedly.

Reading values back needs the same discipline: `get<number>("PORT")` is a promise to the compiler, not a check. Keep it honest with namespaced `registerAs` configuration read through `ConfigType<...>`, or, simpler for a small service, provide the parsed `Env` object under a token:

~~~ts
import { Inject, Injectable } from "@nestjs/common";

export const ENV = Symbol("ENV");

@Injectable()
export class NotesService {
  public constructor(@Inject(ENV) private readonly env: Env) {}

  public pageSizeCap(): number {
    return this.env.NODE_ENV === "production" ? 100 : 20;
  }
}
~~~

Defaults need a policy. Safe: harmless, visible values such as development `PORT` or `LOG_LEVEL`. Dangerous: anything selecting a real resource or weakening security, such as a fallback `DATABASE_URL` or a default JWT secret. Required in production, defaulted only where a safe development value exists, never default a secret. Startup errors name the variable and reason, never print sensitive values.

> **Common misconception** `ConfigModule` validates because it loads a `.env` file. Loading is not validating. Without a `validate` function or a validation schema, a missing or malformed variable is discovered at first use, which may be deep inside a request.

> **Interview Question** Why fail at startup instead of returning `500` on the first request that needs the bad value? **Model answer:** Startup failure is loud, immediate, and keeps the instance out of rotation. A lazily discovered config error turns a deploy mistake into partial, traffic-dependent failure that health checks may not even detect.

### Mid-chapter task: break your own configuration

Write tests for `validateEnvironment` covering a missing `DATABASE_URL`, `PORT=abc`, `PORT=70000`, and the production-localhost rule. Assert on the failing path, not on the whole error message. Difficulty: Easy. Reference: [Chapter 24 project](../../solutions/ch24/project/README.md).

## DTO classes and runtime validation

TypeScript interfaces and types are erased. class-validator decorators are attached to a runtime class so Nest can inspect validation metadata. class-transformer can turn a plain JSON object into a class instance and normalize values. A global ValidationPipe with transform, whitelist, and forbidNonWhitelisted makes the policy consistent across routes.

There is a tradeoff: classes carry runtime metadata but make transport contracts more framework-shaped. A Zod pipe is an alternative when a schema-first model is preferred; z.infer can share the parsed type between runtime and compile time. In either case, the network value remains untrusted until parsed.

> **Common misconception** A DTO decorator validates every object with that shape. It runs only when a validation pipe or explicit validator actually processes the class instance.

> **Interview Question** Why is a class needed for class-validator? **Model answer:** The decorators attach runtime metadata to a constructor; an erased interface cannot provide a constructor to inspect.


### DTOs in depth: missing, null, optional, and nested

For each field a DTO decides: may it be absent, may it be `null`, what type and range, and how is it normalized. `@IsOptional()` skips validators for `undefined` **or** `null`, so `@IsOptional() @IsString()` accepts explicit `null` into a `string | undefined` field. Reject `null` with `@ValidateIf((dto) => dto.memo !== undefined)`, or type it `string | null` deliberately. For PATCH the distinction is semantic: absent means "leave alone", `null` often means "clear it".

~~~ts
import { Transform, Type } from "class-transformer";
import {
  IsArray, ArrayMaxSize, IsIn, IsOptional, IsString, Matches,
  MaxLength, MinLength, ValidateNested,
} from "class-validator";

export class TransferLineDto {
  @IsString()
  @MinLength(1)
  @MaxLength(64)
  public accountId!: string;

  // Money crosses the wire as a decimal string of minor units.
  // A JSON number cannot represent every bigint, and floats cannot
  // represent decimal money exactly.
  @Matches(/^[1-9]\d*$/, { message: "amountMinor must be a positive integer string" })
  public amountMinor!: string;
}

export class CreateTransferDto {
  @IsIn(["EGP", "USD", "EUR"])
  public currency!: "EGP" | "USD" | "EUR";

  @IsArray()
  @ArrayMaxSize(50)
  @ValidateNested({ each: true })
  @Type(() => TransferLineDto)
  public lines!: TransferLineDto[];

  @Transform(({ value }: { value: unknown }) =>
    typeof value === "string" ? value.trim() : value,
  )
  @IsOptional()
  @IsString()
  @MaxLength(200)
  public memo?: string;
}
~~~

Three details carry the weight. `@Type(() => TransferLineDto)` makes class-transformer build real nested instances; without it `@ValidateNested` sees plain objects with no metadata and validation silently does less. Bounds are everywhere (array size, string length, currency allowlist), because unbounded input is a denial-of-service invitation. And the definite-assignment `!` admits the framework fills these fields: the type claims `title: string`, and only the pipe makes it true. Hand-built DTOs in tests bypass the pipe and prove nothing about validation.

Query strings and route parameters need the same treatment, with one extra wrinkle: everything arrives as a string. A list endpoint should have a query DTO, not a handful of `@Query("limit") limit: string` parameters parsed ad hoc in the handler.

~~~ts
import { Type } from "class-transformer";
import { IsIn, IsInt, IsOptional, Max, Min } from "class-validator";

export class ListNotesQueryDto {
  @Type(() => Number)
  @IsInt()
  @Min(1)
  @Max(100)
  public limit: number = 20;

  @IsOptional()
  @IsIn(["createdAt", "title"])
  public sort: "createdAt" | "title" = "createdAt";

  @IsOptional()
  @IsIn(["asc", "desc"])
  public direction: "asc" | "desc" = "desc";
}
~~~

Defaults live on the class and `@Type(() => Number)` converts explicitly: `?limit=abc` becomes `NaN`, `@IsInt()` rejects it with a `400` instead of a silently defaulted page. For single parameters use `ParseUUIDPipe`, `ParseIntPipe`, or `ParseEnumPipe`; a malformed UUID caught by a pipe is a clean `400`, while one reaching PostgreSQL is a database error you must map.

Mapped types (`PartialType`, `PickType`, `OmitType`, `IntersectionType` from `@nestjs/mapped-types`) save repetition when a DTO genuinely derives from another. But `PartialType` is shallow and indiscriminate: it makes fields optional that an update should never touch and does not partial-ize nested objects. A DTO is a public contract, not a code-reuse mechanism; write a separate one when the rules differ in substance.

Response DTOs are the mirror image. The project returns `{ data: note }` where `note` is already a plain application object, which is the right shape. When a persistence model is richer than the API, map explicitly:

~~~ts
export interface NoteResponseDto {
  id: string;
  title: string;
  createdAt: string;
}

export function toNoteResponse(row: {
  id: string;
  title: string;
  tenantId: string;
  internalScore: number;
  createdAt: Date;
}): NoteResponseDto {
  return { id: row.id, title: row.title, createdAt: row.createdAt.toISOString() };
}
~~~

An explicit mapper is boring, testable, and cannot be bypassed by adding a column. `ClassSerializerInterceptor` with `@Exclude()`/`@Expose()` works only where applied and exposes whatever you forgot to exclude. For tenant or financial data, prefer the mapper whose default exposes nothing.

### ValidationPipe options, one by one

The three options in the project look like boilerplate. Each one closes a specific hole, and each has a failure mode when used alone.

- `whitelist: true` strips properties with no decorator. Alone it silently deletes client input: a renamed field becomes silent data loss.
- `forbidNonWhitelisted: true` turns that strip into a `400`, and only works with `whitelist`. Usually the better public contract, since unknown fields are client bugs; the cost is strictness when a newer client sends a field an older server lacks, which is a versioning decision.
- `transform: true` builds a real DTO instance, runs `@Transform`/`@Type`, and converts primitive parameters by metatype. Without it the handler gets a plain lookalike object and class defaults do not apply.

Decide two related options deliberately. `enableImplicitConversion` guesses conversions from declared types; boolean and date guessing has surprising cases, so prefer explicit `@Type`/`@Transform` and test `"false"`, `""`, `"0"`. `skipMissingProperties` sounds right for PATCH but globally lets POST omit required fields; model partial updates with `PartialType` instead.

Error shape is contract too. Nest defaults to `400` with message strings clients cannot reliably map to fields. An `exceptionFactory` can return stable field paths; some APIs use `422` for invalid bodies and `400` for malformed JSON. Either is defensible, an undocumented mixture is not. Name fields and rules, never SQL or stack traces.

Where the pipe is registered decides whether tests exercise it. `useGlobalPipes` in `main.ts` does not run when a test builds the app from `AppModule`, which is why the project test installs it again by hand. The `APP_PIPE` provider puts one definition in the module graph for both.

~~~ts
import { Module, ValidationPipe } from "@nestjs/common";
import { APP_PIPE } from "@nestjs/core";

@Module({
  providers: [
    {
      provide: APP_PIPE,
      useValue: new ValidationPipe({
        transform: true,
        whitelist: true,
        forbidNonWhitelisted: true,
      }),
    },
  ],
})
export class AppModule {}
~~~

### class-validator DTOs versus a Zod pipe

Both approaches parse untrusted input into a trusted shape. They differ in where the contract lives and what else can reuse it.

| Question | class DTO + ValidationPipe | Zod schema + custom pipe |
| --- | --- | --- |
| Contract defined as | Decorated class | Schema value |
| Static type comes from | The class itself | `z.infer<typeof schema>` |
| Unknown keys | `whitelist` / `forbidNonWhitelisted` | `.strict()` rejects, default strips |
| Transforms | `@Transform`, `@Type` decorators | `.transform(...)`, `z.coerce` in the schema |
| Nest integration | Built in, global pipe, mapped types | You write and register the pipe |
| OpenAPI generation | Decorator-driven via `@nestjs/swagger` | Needs a bridge library or manual schemas |
| Reuse outside Nest | Awkward, classes carry framework metadata | Schema is a plain value, shareable with a frontend |
| Cross-field rules | Custom validators, more ceremony | `.superRefine(...)` on the object schema |

A Zod pipe is small. It implements `PipeTransform`, parses, and converts a `ZodError` into the same HTTP error shape the rest of the API uses:

~~~ts
import { BadRequestException, Injectable, type PipeTransform } from "@nestjs/common";
import { z } from "zod";

export const createNoteSchema = z
  .object({
    title: z.string().trim().min(1).max(120),
  })
  .strict();

export type CreateNoteInput = z.infer<typeof createNoteSchema>;

@Injectable()
export class ZodValidationPipe implements PipeTransform {
  public constructor(private readonly schema: z.ZodType) {}

  public transform(value: unknown): unknown {
    const result = this.schema.safeParse(value);
    if (!result.success) {
      throw new BadRequestException({
        message: "Validation failed",
        errors: result.error.issues.map((issue) => ({
          path: issue.path.join("."),
          message: issue.message,
        })),
      });
    }
    return result.data;
  }
}

// In a controller:
// @Post()
// create(@Body(new ZodValidationPipe(createNoteSchema)) body: CreateNoteInput) {}
~~~

Notice `.strict()`: without it, Zod strips unknown keys silently, which is whitelist without `forbidNonWhitelisted`. Whichever library you pick, make the unknown-key policy explicit and test it, because both defaults are quieter than most APIs want.

Choose class DTOs when the codebase is decorator-shaped and `@nestjs/swagger` generates OpenAPI from DTOs. Choose Zod when the schema must also run in a frontend, worker, or shared contracts package, cross-field rules are common, or you want one schema language for config and requests. Do not mix both per endpoint without a stated rule: two stacks means two error shapes and two unknown-key policies.

> **Common misconception** Zod (or class-validator) makes the handler input "safe" in every sense. Parsing proves shape, not permission and not invariants. A perfectly parsed transfer can still overdraw an account or belong to another tenant.

### Mid-chapter task: one contract, two implementations

Implement `CreateTransferDto` above as a Zod schema with `.strict()`, then write a table-driven test that feeds both implementations the same ten payloads (valid, unknown key, `null` memo, empty lines, oversized array, float amount, and so on) and asserts they agree on accept or reject. Where they disagree, decide which behavior the API wants and fix the other. Difficulty: Medium. Reference: [Chapter 24 project](../../solutions/ch24/project/README.md).

## Persistence providers and transaction boundaries

Create the pg Pool and Drizzle instance in an outer platform provider. Export a database token and inject it into a repository adapter. Own pool shutdown through a lifecycle provider and call end once during application shutdown. The domain package should not import Nest, Drizzle, or pg.

For multi-step work, define a unit-of-work or transaction port. The application service begins the transaction, passes a transaction handle to repositories, performs invariant checks, then commits. Avoid hidden per-method transactions that make two repository calls commit separately. Keep remote awaits outside a transaction whenever possible because they extend lock duration and couple database availability to another service.


### Prisma, TypeORM, and Drizzle inside Nest

Chapter 19 compared these tools as query layers. In Nest the extra question is lifecycle: who creates the client, who closes it, and how a test replaces it. The answer is always a provider. What differs is how much of the data layer the framework module manages for you.

With Prisma, a `PrismaService` extends `PrismaClient`, connects in `onModuleInit`, disconnects on shutdown, and services call `prisma.note.findMany(...)`. Convenient, but every service now speaks Prisma, so unit tests mock Prisma's surface. The project's token-and-repository shape is stricter: only the adapter imports Prisma. Choose strict when domain logic matters or tests run without PostgreSQL; choose direct injection for small CRUD where a repository would only forward calls. A forwarding repository is indirection, not architecture.

With TypeORM, `TypeOrmModule.forRootAsync(...)` builds the `DataSource` from injected config, `forFeature([NoteEntity])` registers repositories, and `@InjectRepository(NoteEntity)` injects one. Keep `synchronize` off outside throwaway development (it rewrites schema without a reviewed migration) and run committed migrations as an explicit deploy step. Entities are persistence models: never return one from a controller as-is.

Drizzle, the project's specified adapter, sits between: TypeScript schema, SQL-close query builder, and a client you build from a `pg` pool and provide under a token. Whoever creates the pool owns closing it once, during shutdown. Enable `app.enableShutdownHooks()` or `onApplicationShutdown` never runs on `SIGTERM`.

Three rules survive any tool: migrations are reviewed SQL run in deployment, not an app-start side effect; every tenant query carries the tenant predicate (an ORM `where: { id }` forgetting `tenantId` is an authorization bug with good types); generated client types are not domain types, so map at the adapter boundary.

### Transactions: interactive scope, isolation, and the usual pitfalls

An interactive transaction gives you a callback that receives a transaction-scoped client. Every statement that must commit or roll back together goes through that client, and only that client.

~~~ts
// Prisma (tenantId_id assumes a composite @@id([tenantId, id]))
await prisma.$transaction(
  async (tx) => {
    const from = await tx.account.findUniqueOrThrow({
      where: { tenantId_id: { tenantId, id: fromId } },
    });
    if (from.balanceMinor < amountMinor) throw new ConflictException("insufficient funds");
    await tx.account.update({
      where: { tenantId_id: { tenantId, id: fromId } },
      data: { balanceMinor: { decrement: amountMinor } },
    });
    await tx.ledgerEntry.create({ data: { tenantId, fromId, toId, amountMinor } });
  },
  { isolationLevel: Prisma.TransactionIsolationLevel.Serializable,
    maxWait: 5_000, timeout: 10_000 },
);
~~~

TypeORM spells the same idea as `dataSource.transaction(async (manager) => { ... })`, or with an explicit `QueryRunner` when you need manual control: connect, start, commit or roll back in `catch`, and `release()` in `finally`. Drizzle uses `db.transaction(async (tx) => { ... })`. The spelling differs; the discipline does not. The most common pitfall in all three is using the global client inside the callback, `prisma.account.update(...)` instead of `tx.account.update(...)`. That statement runs on a different connection, outside the transaction: it commits immediately, survives rollback, and can deadlock against locks the transaction itself holds. Code review should treat a bare client reference inside a transaction callback as a defect until proven otherwise.

Isolation level decides which concurrent anomalies are possible, and stronger is not free:

| Level | What it prevents | Cost |
| --- | --- | --- |
| Read Committed (PostgreSQL default) | Dirty reads; each statement sees newly committed data | A read-check-write sequence can still race |
| Repeatable Read | Non-repeatable reads within the transaction | Serialization failures on write conflicts |
| Serializable | Anomalies equivalent to no serial order | More aborts; the whole transaction must be retryable |

For a transfer, Read Committed plus `SELECT ... FOR UPDATE` on the account rows in stable ID order (Chapter 19) is often enough, because the locks serialize the critical section. Serializable is the right tool when the invariant spans a predicate, such as "at most three active loans", where there is no single row to lock. Either way, plan for aborts: deadlock (`40P01`) and serialization failure (`40001`) are normal under contention, and the correct response is a bounded retry of the whole unit of work with backoff and jitter, never a retry of one statement inside a doomed transaction. Retrying is only safe when the operation is idempotent or carries an idempotency key recorded in the same transaction, so a retry after an ambiguous commit discovers the first attempt instead of duplicating it.

A transaction holds a pooled connection for its whole life, so slow transactions exhaust the pool; set `maxWait` and `timeout` deliberately. Keep remote calls outside: risk-check first, or record intent in an outbox row and publish after commit (Chapter 26). Do not nest casually (join or savepoint semantics surprise), and never report success before commit resolves; a dropped commit connection means unknown outcome, which idempotency keys exist for.

> **Interview Question** Your transfer code reads the balance, checks it in TypeScript, then updates, all inside a Read Committed transaction with no row lock. Two concurrent transfers both pass the check. What went wrong, and name two fixes. **Model answer:** The check and the write were not atomic with respect to each other; both transactions read the same pre-debit balance. Fix by locking the rows with `FOR UPDATE` in stable order, by making the update itself conditional (`UPDATE ... WHERE balance_minor >= $amount` and checking the affected row count), or by running at Serializable with whole-transaction retry.

### Mid-chapter task: DTO boundary

Add a transfer DTO with bounded currency, positive decimal-string minor units, and an optional memo. Prove that an unknown property is rejected and malformed money never reaches the service. Difficulty: Medium. Reference: [Chapter 24 project](../../solutions/ch24/project/README.md).

## Response mapping and pagination

Do not return an ORM entity directly. It may expose internal columns, driver-specific values, bigint values that JSON cannot serialize, or fields that were never intended as API contract. Map to an explicit response DTO. For ledger history, query within a tenant and use a stable cursor such as (created_at, id) with a fixed sort direction and bounded page size.


### Pagination, filtering, and sorting without footguns

Offset pagination (`LIMIT 20 OFFSET 40`) supports jumping to page 7 and total counts, but scans discarded rows (deep pages slow down) and drifts under inserts: a new row shifts everything, so a paging client sees one row twice and misses another. Cursor pagination remembers the last row seen and asks for rows after it, fixing both, at the cost of arbitrary page jumps. Offset for small admin lists; cursor for feeds, history, and anything walked to the end.

A cursor needs a total order. `created_at` alone is not one, because two rows can share a timestamp; `(created_at, id)` is, provided `id` is unique and the sort direction is fixed. Fetch one row more than the page size to learn whether a next page exists, without a separate count query:

~~~ts
export interface NoteRow { id: string; title: string; createdAt: Date }
export interface Cursor { createdAt: string; id: string }

export function encodeCursor(row: NoteRow): string {
  const cursor: Cursor = { createdAt: row.createdAt.toISOString(), id: row.id };
  return Buffer.from(JSON.stringify(cursor), "utf8").toString("base64url");
}

export function decodeCursor(raw: string): Cursor {
  let parsed: unknown;
  try {
    parsed = JSON.parse(Buffer.from(raw, "base64url").toString("utf8"));
  } catch {
    throw new BadRequestException("invalid cursor");
  }
  const c = parsed as Partial<Cursor>;
  if (typeof c.id !== "string" || typeof c.createdAt !== "string" ||
      Number.isNaN(Date.parse(c.createdAt))) {
    throw new BadRequestException("invalid cursor");
  }
  return { id: c.id, createdAt: c.createdAt };
}

// Repository query, newest first, tenant always in the predicate:
// SELECT id, title, created_at FROM notes
// WHERE tenant_id = $1 AND (created_at, id) < ($2, $3)
// ORDER BY created_at DESC, id DESC
// LIMIT $4            -- pageSize + 1

export function pageOf(rows: NoteRow[], pageSize: number) {
  const hasNext = rows.length > pageSize;
  const data = hasNext ? rows.slice(0, pageSize) : rows;
  const last = data[data.length - 1];
  return {
    data: data.map((row) => ({ id: row.id, title: row.title,
      createdAt: row.createdAt.toISOString() })),
    nextCursor: hasNext && last ? encodeCursor(last) : null,
  };
}
~~~

Decode the cursor defensively and reject garbage with `400`. It is not a security boundary: forging one is harmless only because the tenant predicate comes from authenticated context, never the cursor. Back the query with a matching index, `(tenant_id, created_at DESC, id DESC)`, or the database sorts every request.

Filtering and sorting follow one rule: the client picks from an allowlist, the server owns the mapping to columns. Never interpolate a client-supplied sort field into SQL, and never pass it unchecked as an ORM `orderBy` key, where it can name internal columns or produce errors that leak schema detail.

~~~ts
const SORT_COLUMNS = {
  createdAt: "created_at",
  title: "title",
} as const;
type SortKey = keyof typeof SORT_COLUMNS;

export function sortClause(sort: SortKey, direction: "asc" | "desc"): string {
  // Both values come from DTO allowlists, never from raw request text.
  return `${SORT_COLUMNS[sort]} ${direction === "asc" ? "ASC" : "DESC"}, id DESC`;
}
~~~

The query DTO makes this safe: `@IsIn(["createdAt", "title"])` guarantees `sort` is a map key before this runs. Same pattern for filters: enums via `@IsIn`, date ranges with `from` before `to` and bounded span, search text as a bound parameter with `%`/`_` escaped for `ILIKE`, page size capped with `@Max(100)`. Document whether a total count is included; `COUNT(*)` over a large set is real work and cursor APIs usually omit it.

### Common mistakes, collected

- Validating with TypeScript types only, so runtime input is never checked.
- `@IsOptional()` quietly accepting `null` into a `string | undefined` field.
- Nested DTOs without `@Type(...)`, so nested validation never runs.
- `whitelist` without `forbidNonWhitelisted` on a public API, silently eating client fields, or the reverse expectation that `forbidNonWhitelisted` works alone.
- Pipe registered in `main.ts` but not in tests, or with different options in each.
- Reading `process.env` outside the config schema, including the string `"false"` treated as true.
- Defaulting a secret or a production database URL to a development value.
- Returning ORM entities, leaking internal columns, relations, and `bigint` values JSON cannot serialize.
- Using the global Prisma/TypeORM/Drizzle client inside a transaction callback.
- Read-check-write without a lock, conditional update, or serializable retry.
- Awaiting a remote service while holding row locks.
- Sorting or filtering by raw client strings, unbounded `limit`, cursor without a tiebreaker column, and any list query missing the tenant predicate.
- `synchronize: true` or auto-migrations in production instead of reviewed migration files.

Unsure where a check belongs? Input alone: DTO or config. Needs caller identity: authorization. Needs stored state: service, inside the acting transaction, backed by a constraint. Most arguments here dissolve once sorted.

### Mid-chapter task: transaction boundary review

Review a service that performs a remote risk-score request after locking account rows. Move the remote work before the transaction or define a reservation workflow, then test the failure timeline. Difficulty: Hard. Reference: [Chapter 24 project](../../solutions/ch24/project/README.md).

## Chapter project: Nest data, validation, and configuration

Complete the [project specification](../../solutions/ch24/project/README.md). It verifies the HTTP DTO boundary and injectable repository port. The real PostgreSQL/Drizzle adapter and migrations are an explicitly unverified extension without DATABASE_URL.

## Recap

- Validate and transform configuration before listening.
- Runtime DTO validation needs a class or schema that exists in JavaScript.
- whitelist strips unknown fields; forbidNonWhitelisted rejects them; transform creates/transforms DTO instances.
- Inject database adapters through outer-layer provider tokens.
- Keep transaction ownership explicit across service and repository calls.
- Map persistence rows to response DTOs.
- Tenant-filtered cursor pagination needs stable ordering.
- Keep external awaits outside locks and long database transactions.

## Self-check quiz

1. Why can an interface not be the runtime target of class-validator?
2. What does forbidNonWhitelisted add beyond whitelist?
3. Why should a pool be closed through an owned lifecycle boundary?
4. Why map ORM entities to response DTOs?
5. What is dangerous about awaiting an external service while account rows are locked?

<details><summary>Answers</summary>

1. Interfaces are erased and have no runtime constructor metadata.
2. It rejects unknown fields rather than silently removing them.
3. Explicit ownership prevents leaked connections and duplicate shutdown behavior.
4. It protects the public contract and avoids exposing internal fields or unserializable values.
5. It lengthens lock duration, increases contention, and couples transaction completion to network latency or failure.

</details>


## Additional tasks and self-check

### Task: cursor pagination under inserts

Implement the cursor page above against the in-memory repository. Write a test that fetches page one, inserts a newer note, then fetches page two with the cursor and asserts no row repeats or disappears. Repeat with offset pagination and show the drift. Difficulty: Medium. Reference: [Chapter 24 project](../../solutions/ch24/project/README.md).

### Task: transaction escape hunt

Take a service that uses an interactive transaction and deliberately introduce one global-client call inside the callback. Write an integration test, or a reasoned timeline if no database is available, showing which write survives a rollback. Difficulty: Hard. Reference: [Chapter 24 project](../../solutions/ch24/project/README.md).

### Additional self-check quiz

1. A field has `@IsOptional() @IsString()` and the client sends `null`. What reaches the handler, and how do you reject `null` while still allowing absence?
2. Why does `forbidNonWhitelisted` do nothing without `whitelist`?
3. When is a repository layer worth it, and when is direct `PrismaService` injection the better call?
4. Why must a serialization failure retry the whole transaction rather than one statement?
5. A cursor encodes only `created_at`. Which rows can be skipped or repeated, and what fixes it?
6. Where does a check like "this note belongs to the caller's tenant" belong: DTO, guard, or service inside the query? Why?

<details><summary>Answers</summary>

1. `null` passes, because `@IsOptional()` skips validation for `null` and `undefined`. Use `@ValidateIf((dto) => dto.field !== undefined)` so an explicit `null` still runs `@IsString()` and fails, or type the field `string | null` and handle it.
2. `forbidNonWhitelisted` only changes how non-whitelisted properties are handled, from stripping to rejecting. Without `whitelist`, no property is classified as non-whitelisted, so nothing is rejected.
3. A repository earns its place when domain logic must be testable without a database or the adapter may change. For small CRUD where it would only forward calls, direct injection is simpler and more honest.
4. The transaction is aborted; its snapshot and locks are gone. Only re-running the whole unit of work against fresh state can succeed, and only if the operation is idempotent or keyed.
5. Rows sharing the cursor timestamp. The comparison cannot tell which of them were already returned. Add a unique tiebreaker, ordering and comparing by `(created_at, id)`.
6. In the service and the query predicate. It needs caller identity and stored state, so a DTO cannot decide it; the tenant predicate in every query makes cross-tenant access return nothing rather than relying on a check after loading.

</details>

## Further reading

- Nest configuration, validation, database integration, and lifecycle event docs.
- class-validator, class-transformer, Zod, Drizzle ORM, node-postgres, PostgreSQL transactions, and Express docs.
- TypeScript Handbook, Node.js docs, javascript.info, and the ECMAScript specification.
