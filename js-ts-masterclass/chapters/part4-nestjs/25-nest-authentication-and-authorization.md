# 25 · Nest Authentication and Authorization

## Overview

Nest guards make authentication and authorization visible in the request pipeline. This chapter verifies an access token before attaching a principal, then checks that principal against route policy. It also covers tenant boundaries, refresh-token rotation, rate limiting, and the difference between Passport and a small hand-written guard.

## Learning objectives

- Verify JWT signatures and claims with an explicit algorithm allowlist.
- Attach only verified user, tenant, and role claims to a request.
- Use custom role metadata and Reflector to enforce route policy.
- Explain why tenant/resource authorization must use server-side data.
- Compare Passport strategies with a focused hand-written Nest guard.
- Describe refresh-token rotation, replay detection, throttling, and hardening.

## Authentication is not authorization

Chapter 21 built the primitives in Express. Nest does not change them; it changes where the checks sit and how visibly they are wired. Two questions are easy to blur, and blurring them is the root of most auth bugs:

- **Authentication (authn):** who is calling? The answer is a *principal*: a small, verified identity object such as `{ sub, tenantId, role }`. It is established once per request, before the handler runs.
- **Authorization (authz):** may this principal do this action on this resource? The answer depends on the route, the tenant, the resource, and sometimes the amount or state involved. It is rarely settled by identity alone.

The status codes encode the split. `401 Unauthorized` (badly named; it means unauthenticated) says the credential is missing, invalid, or expired. `403 Forbidden` says "I know who you are, and you still may not do this." Mixing them up hides bugs: a client that refreshes on 401 loops forever against a permission problem.

Each question also has a natural home in the pipeline:

| Question | Where it is answered | Why there |
| --- | --- | --- |
| Is the token genuine and current? | Authentication guard | Same check for every route; runs before any handler logic |
| May this role call this route at all? | Authorization guard reading route metadata | Declared next to the handler, visible in review |
| May this principal touch this account in this tenant? | Service and repository query | Only the service loads the resource and knows its owner |
| May the database row exist in that state? | Constraints and transaction | Last line of defense if application code is bypassed |

The further down the table, the more specific the facts: a guard sees a route and a token, a service sees the actual account. "The guard allowed it" is therefore never the whole story. Keep guards coarse and services precise.

One decision shapes everything else: stateless tokens versus server-side sessions. A JWT verifies without a database lookup, but a stolen or stale token stays valid until expiry because there is no server record to delete. The compromise used here is a short-lived access token (minutes) plus a revocable, rotating refresh token (days). If instant revocation matters more, as in an admin console, opaque server-side sessions are the honest choice.

> **Rule of Thumb** Authenticate once, at the edge, into a principal. Authorize at every layer that knows a new fact: route, tenant, resource, transaction.

## Authentication guard and principal

The access guard parses a Bearer header, delegates verification to a token service, and attaches a principal. The verifier pins algorithm, issuer, audience, and expiry. It does not trust a decoded payload before checking the signature. jose is the chosen JWT library because the course uses it consistently across Express and Nest, and its verification API makes accepted algorithms explicit.

### Predict the output 1

~~~js
const authorization = "Bearer signed-token";
console.log(authorization.startsWith("Bearer "));
~~~

<details><summary>Answer</summary>

true. The prefix only identifies the credential format; it does not authenticate the token.

</details>

### Predict the output 2

~~~js
const verified = false;
const principal = verified ? { sub: "user-1" } : undefined;
console.log(principal?.sub ?? "reject");
~~~

<details><summary>Answer</summary>

reject. An unverified token must not become a principal.

</details>

### Predict the output 3

~~~js
const user = { tenantId: "tenant-a", role: "operator" };
const requestedTenant = "tenant-b";
console.log(user.tenantId === requestedTenant ? "allow" : "deny");
~~~

<details><summary>Answer</summary>

deny. A valid identity does not prove membership in every tenant.

</details>

### Runnable experiment

<!-- source-file: solutions/ch25/examples/roles/run.ts -->
~~~ts
type Role = "admin" | "operator" | "auditor" | "customer";
const permissions = new Map<Role, ReadonlySet<string>>([
  ["admin", new Set(["transfer:create", "audit:read"])],
  ["operator", new Set(["transfer:create"])],
  ["auditor", new Set(["audit:read"])],
  ["customer", new Set()],
]);
function may(role: Role, action: string): boolean {
  return permissions.get(role)?.has(action) ?? false;
}
console.log("auditor reads audit", may("auditor", "audit:read"));
console.log("operator reads audit", may("operator", "audit:read"));
console.log("customer creates transfer", may("customer", "transfer:create"));
~~~

Expected output:

~~~text
auditor reads audit true
operator reads audit false
customer creates transfer false
~~~

Why it works this way: authentication establishes a principal; role policy maps the principal to coarse capabilities. Resource ownership and tenant membership still need to be checked for each operation.

> **Common misconception** A role in a signed token is the entire authorization decision. Roles may be stale and do not prove ownership or membership in the resource tenant.

> **Interview Question** Why run the access-token guard before the role guard? **Model answer:** The role guard needs a verified principal. Authentication runs first so authorization never inspects unverified claim data.

> **Interview Question** What should a guard do with an expired token? **Model answer:** Reject it as unauthenticated and require a valid access token or refresh flow.

### Anatomy of the token, and verifying it with jose

A JWT is three base64url segments: header, payload, signature. Base64url is encoding, not encryption, so anyone holding the token can read the payload; never put secrets or sensitive personal data in claims. The signature only proves a key holder issued it unaltered.

The claims used here each earn their place: `sub` (user ID), `tenantId`, `role`, `iss` (issuer), `aud` (which API the token is for), `iat`, and `exp`. Verifying means checking all of them: a correctly signed token for another audience or a staging issuer must still be rejected.

The reference `TokenService` below is the heart of the chapter project. Issuing and verifying live in one injectable service; guards never parse tokens themselves.

~~~ts
import { Inject, Injectable, UnauthorizedException } from "@nestjs/common";
import { jwtVerify, SignJWT, type JWTPayload } from "jose";

export type Role = "admin" | "operator" | "auditor" | "customer";
export type Principal = Readonly<{ sub: string; tenantId: string; role: Role }>;
export const AUTH_SECRET = Symbol("AUTH_SECRET");

const roleSet = new Set<Role>(["admin", "operator", "auditor", "customer"]);

@Injectable()
export class TokenService {
  public constructor(
    @Inject(AUTH_SECRET) private readonly secret: Uint8Array,
  ) {}

  public async issue(
    principal: Principal,
    nowSeconds = Math.floor(Date.now() / 1000),
  ): Promise<string> {
    return new SignJWT({ tenantId: principal.tenantId, role: principal.role })
      .setProtectedHeader({ alg: "HS256", typ: "JWT" })
      .setIssuer("ledgerly-course")
      .setAudience("ledgerly-api")
      .setSubject(principal.sub)
      .setIssuedAt(nowSeconds)
      .setExpirationTime(nowSeconds + 300)
      .sign(this.secret);
  }

  public async verify(
    token: string,
    nowSeconds = Math.floor(Date.now() / 1000),
  ): Promise<Principal> {
    try {
      const { payload } = await jwtVerify(token, this.secret, {
        algorithms: ["HS256"],
        issuer: "ledgerly-course",
        audience: "ledgerly-api",
        requiredClaims: ["sub", "exp"],
        clockTolerance: 5,
        currentDate: new Date(nowSeconds * 1000),
      });
      return this.toPrincipal(payload);
    } catch {
      throw new UnauthorizedException("invalid access token");
    }
  }

  private toPrincipal(payload: JWTPayload): Principal {
    const role = payload.role;
    if (
      typeof payload.sub !== "string" ||
      typeof payload.tenantId !== "string" ||
      typeof role !== "string" ||
      !roleSet.has(role as Role)
    ) {
      throw new UnauthorizedException("invalid access token claims");
    }
    return { sub: payload.sub, tenantId: payload.tenantId, role: role as Role };
  }
}
~~~

Read the verify options as a checklist. `algorithms: ["HS256"]` is the server-controlled allowlist: the header may *claim* an algorithm, but jose rejects anything unlisted, blocking `alg=none` and confusion attacks that sign HS256 with a public key as the HMAC secret. `issuer` and `audience` pin who minted the token and for whom. `clockTolerance: 5` allows five seconds of clock skew; keep it small, since tolerance is extra token life. `toPrincipal` validates claim *shapes*: `role: "superuser"` or a numeric `tenantId` is rejected, not cast. Types are compile-time promises; runtime data needs runtime checks.

HS256 is a shared-secret HMAC: every verifier can also forge, acceptable inside one service. When several services verify one issuer's tokens, prefer EdDSA or RS256, publish public keys as a JWKS, and select by `kid` from your own key set. Rotate by publishing the new key, signing with it, and retiring the old key after the longest token lifetime, so in-flight tokens keep verifying.

### The guard itself

The guard is deliberately boring: read the header, delegate to `TokenService`, attach the principal, return `true`. Anything else throws `UnauthorizedException`, which Nest turns into a 401 before the handler runs.

~~~ts
import {
  createParamDecorator,
  Injectable,
  SetMetadata,
  UnauthorizedException,
  type CanActivate,
  type ExecutionContext,
} from "@nestjs/common";
import { Reflector } from "@nestjs/core";
import type { Request } from "express";
import { TokenService, type Principal, type Role } from "./auth.js";

export const ROLES_KEY = "roles";
export const IS_PUBLIC_KEY = "isPublic";
export const Roles = (...roles: Role[]) => SetMetadata(ROLES_KEY, roles);
export const Public = () => SetMetadata(IS_PUBLIC_KEY, true);
export const CurrentPrincipal = createParamDecorator(
  (_data: unknown, context: ExecutionContext): Principal | undefined =>
    context.switchToHttp().getRequest<Request>().principal,
);

declare module "express-serve-static-core" {
  interface Request {
    principal?: Principal;
  }
}

@Injectable()
export class AccessTokenGuard implements CanActivate {
  public constructor(
    private readonly tokens: TokenService,
    private readonly reflector: Reflector,
  ) {}

  public async canActivate(context: ExecutionContext): Promise<boolean> {
    const isPublic = this.reflector.getAllAndOverride<boolean>(IS_PUBLIC_KEY, [
      context.getHandler(),
      context.getClass(),
    ]);
    if (isPublic) return true;
    const request = context.switchToHttp().getRequest<Request>();
    const header = request.headers.authorization;
    if (!header?.startsWith("Bearer "))
      throw new UnauthorizedException("bearer token required");
    request.principal = await this.tokens.verify(
      header.slice("Bearer ".length),
    );
    return true;
  }
}
~~~

Three details matter. The principal is attached to the request, whose Express interface is extended by declaration merging so `request.principal` is typed. `@CurrentPrincipal()` reads that field so handlers get the principal as an argument. The `Bearer ` prefix check is strict: pick one header contract, document it, and test it instead of accepting every variant. Note what the guard ignores: body, query, and any client-supplied role or tenant field. Those are attacker-controlled and play no part in identity.

> **Warning** Never decode a token with `jwtDecode` or manual base64 parsing and act on the claims "just to route the request" before verification. Any branch taken on unverified claims is a branch the attacker controls.

## Roles, metadata, and tenant policy

@Roles("admin", "auditor") stores metadata on a handler. RolesGuard asks Reflector for handler/class metadata and compares it with the principal. @Public() can mark a route that skips a global access guard. This is policy wiring; it is not a replacement for service-level resource checks.

Tenant-scoped operations should take the tenant from a verified principal or trusted membership context, then query with tenant predicates. For a transfer, load membership and account ownership under the same tenant boundary. Prefer composite foreign keys and repository methods such as findAccount(tenantId, accountId) over global lookups that filter after loading.

### Mid-chapter task: tenant-scoped authorization

An operator from tenant A guesses an account ID owned by tenant B. Trace the request through guard, service, and SQL. Add membership and composite tenant predicates, then test denial. Difficulty: Hard. Reference: [tenant authorization](../../solutions/ch25/tasks/tenant-authorization.md).

### Reflector and metadata in depth

`@Roles(...)` and `@Public()` do not run code at request time. `SetMetadata` attaches data to the handler or class when the decorator is evaluated, and the guard reads it back through `Reflector`. Two read methods cover most policy shapes:

- `getAllAndOverride(key, [handler, class])` returns the first value found, handler before class. Use it when the handler should *replace* class policy, as with `@Public()` and `@Roles()`: a method-level `@Roles("admin")` on an auditor-readable controller narrows that one route.
- `getAllAndMerge(key, [handler, class])` concatenates array values from both levels. Use it when requirements accumulate, for example class-level `@RequirePermissions("audit:read")` plus handler-level `@RequirePermissions("audit:export")` meaning both are required.

Choosing wrong is a silent policy change: override drops class requirements, merge can make a route impossible to open. Test the precedence you chose, at both levels.

### Roles versus permissions

Roles answer "what kind of user is this?"; permissions answer "what may be done?" with strings like `audit:read`. Roles read well on controllers, but permissions age better: when auditors split into those who may export and those who may not, one mapping changes instead of every role check. A middle ground keeps roles in the token, maps them to permissions in one server-side place, and guards by permission. The `RolesGuard` from the reference and a `PermissionsGuard` in the same `authorization.ts` file look like this:

~~~ts
@Injectable()
export class RolesGuard implements CanActivate {
  public constructor(private readonly reflector: Reflector) {}

  public canActivate(context: ExecutionContext): boolean {
    const required = this.reflector.getAllAndOverride<readonly Role[]>(
      ROLES_KEY,
      [context.getHandler(), context.getClass()],
    );
    if (!required || required.length === 0) return true;
    const principal = context.switchToHttp().getRequest<Request>().principal;
    if (!principal)
      throw new UnauthorizedException("authenticated principal required");
    return required.includes(principal.role);
  }
}

export const PERMISSIONS_KEY = "permissions";
export const RequirePermissions = (...permissions: string[]) =>
  SetMetadata(PERMISSIONS_KEY, permissions);

const rolePermissions = new Map<Role, ReadonlySet<string>>([
  ["admin", new Set(["transfer:create", "audit:read", "audit:export"])],
  ["operator", new Set(["transfer:create"])],
  ["auditor", new Set(["audit:read"])],
  ["customer", new Set()],
]);

@Injectable()
export class PermissionsGuard implements CanActivate {
  public constructor(private readonly reflector: Reflector) {}

  public canActivate(context: ExecutionContext): boolean {
    const required = this.reflector.getAllAndMerge<string[]>(PERMISSIONS_KEY, [
      context.getHandler(),
      context.getClass(),
    ]);
    if (!required || required.length === 0) return true;
    const principal = context.switchToHttp().getRequest<Request>().principal;
    if (!principal)
      throw new UnauthorizedException("authenticated principal required");
    const granted = rolePermissions.get(principal.role) ?? new Set<string>();
    return required.every((permission) => granted.has(permission));
  }
}
~~~

Returning `false` from a guard makes Nest respond 403; throwing `UnauthorizedException` makes it 401. The guard above uses that distinction on purpose: no principal means authentication never happened (401), a principal without the permission means forbidden (403).

Two cautions. A role in a token is a snapshot: demote a user and existing tokens keep the old role until expiry, so keep lifetimes short and re-check current data for sensitive actions. And `return true` with no metadata is fail-open for a forgotten decorator; on sensitive controllers require explicit metadata, or test that every route has `@Public()` or a policy decorator.

### Global guard, public routes, and guard order

Per-controller `@UseGuards(...)` works until someone adds a controller and forgets. A global guard inverts the default: every route requires authentication unless `@Public()`. That is an `APP_GUARD` provider:

~~~ts
import { Module } from "@nestjs/common";
import { APP_GUARD } from "@nestjs/core";
import { AccessTokenGuard, RolesGuard } from "./authorization.js";

@Module({
  providers: [
    { provide: APP_GUARD, useClass: AccessTokenGuard },
    { provide: APP_GUARD, useClass: RolesGuard },
  ],
})
export class AuthModule {}
~~~

Order matters: the role guard reads the principal the access guard attached, so bind authentication first and prove it with a test (no token on an admin route gives 401, not 403). Treat `@Public()` as a security decision: prefer handlers over whole controllers, since class-level `@Public()` exposes routes added later. Keep the public list (login, health) short and review it like firewall rules.

### Tenant policy and IDOR in depth

The classic multi-tenant bug is IDOR (insecure direct object reference, also called broken object-level authorization): the route is authenticated, the role is allowed, but the *object* belongs to someone else. `GET /accounts/acc-123` where `acc-123` is another tenant's account must fail even for a valid operator. Guards cannot see this, because the guard does not load the account. The service must scope every lookup by the verified tenant:

~~~ts
import { NotFoundException } from "@nestjs/common";
import type { Principal } from "./auth.js";

export interface Account {
  id: string;
  tenantId: string;
  balanceMinor: bigint;
}

export interface AccountRepository {
  findAccount(tenantId: string, accountId: string): Promise<Account | undefined>;
}

export class AccountsService {
  public constructor(private readonly accounts: AccountRepository) {}

  public async getAccount(
    principal: Principal,
    accountId: string,
  ): Promise<Account> {
    const account = await this.accounts.findAccount(
      principal.tenantId,
      accountId,
    );
    if (!account) throw new NotFoundException("account not found");
    return account;
  }
}
~~~

`tenantId` is a required parameter, so callers cannot forget it, and the SQL carries both predicates: `WHERE tenant_id = $1 AND id = $2`. Loading by ID and comparing afterwards is one forgotten comparison from a leak. Make the wrong query hard to write, and add composite foreign keys such as `(tenant_id, account_id)` referencing `(tenant_id, id)` so even buggy code cannot link rows across tenants.

Never take the tenant from the client: a `tenantId` in body, query, or header is a claim, not a fact. It comes from the verified principal or a membership lookup; switching tenants means checking membership and issuing a new token, not editing a header. Answer cross-tenant probes with 404 when existence is sensitive, since 403 confirms the ID is real and invites enumeration.

> **Common misconception** Filtering a list response by tenant in the controller is tenant isolation. If the underlying query loaded every tenant's rows, pagination, counts, and error paths can still leak, and the next endpoint will forget the filter. Scope the query itself.

## Refresh-token rotation and browser clients

Access tokens are short-lived. A refresh token is longer-lived and must be revocable. Store a digest, token family, expiry, revoked timestamp, and successor ID. Under a transaction, lock the presented token row, reject revoked/expired tokens, mark it used, and insert a successor. If a used token is replayed, revoke the family and require login.

For browser use, place refresh credentials in Secure, HttpOnly cookies with an intentional SameSite policy. Add CSRF protection for cookie-authenticated state-changing requests. Do not put long-lived refresh tokens in localStorage.

### Mid-chapter task: refresh replay detection

Model a token family with old-token digest, revoked time, successor ID, and family revocation. Explain concurrent refresh serialization and replay response. Difficulty: Hard. Reference: [refresh replay](../../solutions/ch25/tasks/refresh-replay.md).

### Refresh rotation in depth

Rotation turns a stolen refresh token into a tripwire. Store its digest, a family ID shared by all successors, expiry, a used timestamp, and the successor ID. The token is high-entropy random, so a fast SHA-256 digest is right here, unlike passwords: there is nothing to guess, and the digest only neutralizes a database leak.

~~~ts
import { createHash, randomBytes } from "node:crypto";

export function newRefreshToken(): { token: string; digest: string } {
  const token = randomBytes(32).toString("base64url");
  const digest = createHash("sha256").update(token).digest("hex");
  return { token, digest };
}

export function digestRefreshToken(token: string): string {
  return createHash("sha256").update(token).digest("hex");
}
~~~

Refresh is a small state machine in one transaction with the row locked (`SELECT ... FOR UPDATE`), because concurrent refreshes with one token are the race an attacker wants to win:

1. Look up the row by digest. No row: reject as unauthenticated.
2. Row expired, or family already revoked: reject.
3. Row already used (revoked timestamp set, successor exists): this is replay. Either the legitimate client lost a race, or a stolen token was presented twice. Revoke the whole family and require a fresh login.
4. Otherwise mark the row used, insert the successor in the same family, and commit both changes together. Return the new access token and the new refresh token.

Step 3 has a usability edge: a client retrying after a network timeout can present the just-rotated token and revoke its own family. A grace window of a few seconds returning the same successor softens replay detection, so log its use and document the trade-off if you add one. Bound the family with an absolute lifetime (say 30 days from login) or rotation lets sessions live forever. Logout revokes the family; it cannot recall an unexpired access token, another reason that lifetime is minutes. Instant access revocation needs a token-version or denylist check in the guard, accepting the lookup statelessness avoided.

### Password hashing and the login endpoint

Tokens start at login. Store Argon2id hashes and keep the failure response identical for unknown users and wrong passwords:

~~~ts
import argon2 from "argon2";

export async function hashPassword(password: string): Promise<string> {
  if (password.length < 12 || password.length > 256)
    throw new Error("password length out of policy");
  return argon2.hash(password, { type: argon2.argon2id });
}

export function verifyPassword(
  hash: string,
  password: string,
): Promise<boolean> {
  return argon2.verify(hash, password);
}

export function passwordNeedsRehash(hash: string): boolean {
  return argon2.needsRehash(hash);
}
~~~

The encoded hash carries its salt and cost parameters, so verification needs no extra columns. Three details matter. Timing: verify against a precomputed dummy hash for unknown users, or response time reveals which emails exist. Maximum length: Argon2 on unbounded input is a denial-of-service lever, so reject absurd lengths, but never truncate, which makes distinct passwords collide. Upgrades: `needsRehash` lets you rehash at the next successful login, the only moment plaintext is available, after raising costs. Throttle per account and source, and consider breached-password screening and MFA for privileged roles; hashing does not stop credential stuffing.

## Passport, throttling, and hardening

Passport provides a mature strategy abstraction for common credential mechanisms and integrates with guards. It is helpful when the service supports several strategies or standard OAuth flows. A hand-written guard can be smaller for one explicit Bearer-token format, but then the team owns extraction, errors, testing, and strategy boundaries. Keep credential verification in an injectable service either way.

@nestjs/throttler can provide a global or route-specific guard with bounded limits. Rate-limit login and refresh by multiple dimensions where possible, such as account and source address, while avoiding a single spoofable header. Also limit request size, set timeouts, rotate signing keys with an overlap, and log authorization failures without logging credentials.

### Testing guards

Test guards at two levels. Unit tests use fakes and a minimal `ExecutionContext`, making precedence and metadata cases cheap to enumerate:

~~~ts
import type { ExecutionContext } from "@nestjs/common";
import type { Principal, Role } from "./auth.js";
import { RolesGuard } from "./authorization.js";

function contextWith(principal: Principal | undefined): ExecutionContext {
  const request = { principal, headers: {} };
  return {
    getHandler: () => () => undefined,
    getClass: () => class {},
    switchToHttp: () => ({ getRequest: () => request }),
  } as unknown as ExecutionContext;
}

export function rolesGuardAllows(
  principal: Principal | undefined,
  required: readonly Role[] | undefined,
): boolean {
  const reflector = { getAllAndOverride: () => required };
  const guard = new RolesGuard(reflector as never);
  return guard.canActivate(contextWith(principal));
}
~~~

`RolesGuard` in the reference returns `false` for a wrong role (Nest responds 403) and throws `UnauthorizedException` only when the principal is missing (401), so tests should assert exactly that contract rather than inventing exceptions. The point of the fake is to pin behavior down, including the fail-open "no metadata means allow" case, so a future refactor cannot change policy silently.

End-to-end tests prove the wiring: real module, real jose signing, Supertest requests. Automate this matrix per protected route: no token 401; expired or tampered token 401; wrong role 403; another tenant's resource 404; right role and tenant 200; public routes answer without a token, unmarked ones do not. The reference tests cover the auditor/operator split and missing/expired tokens. Use `overrideProvider` for the secret or repository, but never mock the guard itself, since its wiring is under test.

### Common mistakes checklist

| Mistake | Consequence | Fix |
| --- | --- | --- |
| Decoding claims before verifying | Attacker-chosen role and tenant | Verify first; branch only on the principal |
| Trusting `alg` from the token header | `none` or algorithm confusion | Server-side algorithm allowlist |
| Reading role or tenant from body, query, or header | Trivial privilege escalation | Take both from the verified principal |
| Checking role but not resource ownership | IDOR across users and tenants | Tenant-scoped queries in the service |
| Class-level `@Public()` | New routes exposed by default | Handler-level `@Public()`, reviewed list |
| Role guard bound before access guard | 403s or crashes instead of 401 | Bind authn first; test the order |
| Refresh token in `localStorage` | Any XSS steals a long-lived credential | Secure, HttpOnly cookie plus CSRF defense |
| Logging `Authorization` headers | Working credentials in log storage | Log principal ID and route, never the token |
| Throttling by one spoofable header | Limits bypassed or users locked out | Combine account and source; trust proxy headers only from your proxy |
| Long-lived access tokens "for convenience" | Stolen token works for hours; stale roles | Minutes-long access, rotating refresh |

### Decision reasoning, summarized

Passport versus a hand-written guard: Passport when several strategies (local, OAuth, SAML) or an existing Passport codebase make its abstraction pay; the small guard when one credential format exists and seeing every check matters. Either way, verification belongs in an injectable service, unit-testable and reusable outside HTTP.

Roles versus permissions: roles while the set is small; permissions when one role needs different capabilities in different places. Global guard with `@Public()` exceptions fails closed for new routes; per-route binding suits mostly-public APIs. JWT when verification must scale and a minutes-long revocation delay is acceptable; sessions when instant revocation matters more. Write each reason in an ADR, or the next engineer re-litigates it.

## Chapter project: Nest authentication and authorization

Complete the project specification in solutions/ch25/project/README.md. The reference uses real jose signing and Nest guards. The ThrottlingModule compiles and is part of the assembled application; loading that module inside the current Jest ESM runtime hits a dependency cycle, so its runtime integration is explicitly unverified here.

## Additional tasks

### Task: permission mapping refactor

Replace the `@Roles("admin", "auditor")` check on the audit route with `@RequirePermissions("audit:read")` and the `PermissionsGuard` from this chapter. Keep the end-to-end matrix green, then add an `audit:export` route that auditors cannot call. Difficulty: Medium.

### Task: public-route audit

Write a test that enumerates every route in the application and fails if a route is neither `@Public()` nor covered by a role or permission decorator. Explain how you enumerate routes in Nest and what the test cannot prove. Difficulty: Hard.

### Task: tenant switch flow

Design tenant switching for a user who belongs to two tenants: membership check, new token issue, refresh-family handling, and what happens to the old access token. State which tenant value the client is allowed to send and how the server validates it. Difficulty: Hard.

## Recap

- A decoded token is untrusted until signature and claims are verified.
- Guards run before route handlers and can attach verified principals.
- Reflector reads metadata; it does not replace resource-level policy checks.
- Tenant membership and ownership must be enforced at service and database boundaries.
- Refresh tokens should be digested, rotated atomically, and replay-detected.
- Passport is useful for multiple standard strategies; a small guard can fit one explicit scheme.
- Throttling and request limits reduce abuse but do not replace authorization.

## Self-check quiz

1. Predict which of auditor, operator, and customer can read audit logs in the runnable experiment.
2. Why must token algorithm policy be server-controlled?
3. Why can a valid operator token still be unauthorized for an account?
4. What should happen when a revoked refresh token is presented again?
5. When is Passport a better choice than a small hand-written guard?

<details><summary>Answers</summary>

1. Auditor only.
2. The attacker controls the token header; trusting it can enable algorithm confusion or unsigned tokens.
3. The account may belong to another tenant or the operator may lack resource-level permission.
4. Detect replay and revoke the token family, then require reauthentication according to policy.
5. When several credential strategies or standard Passport integrations are needed and the shared ecosystem outweighs the abstraction cost.

</details>

### Extra self-check

6. A request with a valid operator token asks for another tenant's account and receives 404. Which layer produced that answer, and why not the guard?
7. Why is SHA-256 acceptable for storing refresh-token digests but not for storing passwords?
8. Handler metadata says `@Roles("admin")` and class metadata says `@Roles("auditor")`. With `getAllAndOverride` and handler-first targets, who may call the route, and how would `getAllAndMerge` change the meaning?
9. An admin demotes a user from operator to customer. When does the change take effect for access tokens, for refresh, and what would you add if it had to be immediate?
10. Why does a class-level `@Public()` become more dangerous over time, even if it is correct today?

<details><summary>Answers</summary>

6. The service and its tenant-scoped query: no row matches under the principal's tenant, so it reports not found without confirming the account exists elsewhere.
7. Refresh tokens are high-entropy random values, so guessing one from its digest is infeasible and a fast digest only needs to neutralize a database leak. Passwords are low-entropy human choices, so storage must make each guess expensive with a salted, memory-hard hash such as Argon2id.
8. Only admins: override returns the handler value and ignores the class value. Merge would combine both lists, so under the usual "any listed role" reading auditors would also pass, which is a different policy, not a stricter one.
9. Existing access tokens keep the role until expiry, minutes later; refresh re-reads role and membership, so it lands by the next refresh. Immediate effect needs a per-request server check such as token version or denylist.
10. Every route added to the controller later inherits public access silently. The decorator was reviewed for today's routes, not for tomorrow's, so the safe default flips from deny to allow as the controller grows.

</details>

## Further reading

- Nest guards, authorization, authentication, and rate limiting documentation.
- jose, Passport, and OWASP authentication/session cheat sheets.
- MDN cookies and CORS, Express 5, Node docs, TypeScript Handbook, javascript.info, and the ECMAScript specification.
