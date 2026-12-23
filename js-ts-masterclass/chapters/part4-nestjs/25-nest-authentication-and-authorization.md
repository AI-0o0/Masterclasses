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

## Roles, metadata, and tenant policy

@Roles("admin", "auditor") stores metadata on a handler. RolesGuard asks Reflector for handler/class metadata and compares it with the principal. @Public() can mark a route that skips a global access guard. This is policy wiring; it is not a replacement for service-level resource checks.

Tenant-scoped operations should take the tenant from a verified principal or trusted membership context, then query with tenant predicates. For a transfer, load membership and account ownership under the same tenant boundary. Prefer composite foreign keys and repository methods such as findAccount(tenantId, accountId) over global lookups that filter after loading.

### Mid-chapter task: tenant-scoped authorization

An operator from tenant A guesses an account ID owned by tenant B. Trace the request through guard, service, and SQL. Add membership and composite tenant predicates, then test denial. Difficulty: Hard. Reference: [tenant authorization](../../solutions/ch25/tasks/tenant-authorization.md).

## Refresh-token rotation and browser clients

Access tokens are short-lived. A refresh token is longer-lived and must be revocable. Store a digest, token family, expiry, revoked timestamp, and successor ID. Under a transaction, lock the presented token row, reject revoked/expired tokens, mark it used, and insert a successor. If a used token is replayed, revoke the family and require login.

For browser use, place refresh credentials in Secure, HttpOnly cookies with an intentional SameSite policy. Add CSRF protection for cookie-authenticated state-changing requests. Do not put long-lived refresh tokens in localStorage.

### Mid-chapter task: refresh replay detection

Model a token family with old-token digest, revoked time, successor ID, and family revocation. Explain concurrent refresh serialization and replay response. Difficulty: Hard. Reference: [refresh replay](../../solutions/ch25/tasks/refresh-replay.md).

## Passport, throttling, and hardening

Passport provides a mature strategy abstraction for common credential mechanisms and integrates with guards. It is helpful when the service supports several strategies or standard OAuth flows. A hand-written guard can be smaller for one explicit Bearer-token format, but then the team owns extraction, errors, testing, and strategy boundaries. Keep credential verification in an injectable service either way.

@nestjs/throttler can provide a global or route-specific guard with bounded limits. Rate-limit login and refresh by multiple dimensions where possible, such as account and source address, while avoiding a single spoofable header. Also limit request size, set timeouts, rotate signing keys with an overlap, and log authorization failures without logging credentials.

## Chapter project: Nest authentication and authorization

Complete the project specification in solutions/ch25/project/README.md. The reference uses real jose signing and Nest guards. The ThrottlingModule compiles and is part of the assembled application; loading that module inside the current Jest ESM runtime hits a dependency cycle, so its runtime integration is explicitly unverified here.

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

## Further reading

- Nest guards, authorization, authentication, and rate limiting documentation.
- jose, Passport, and OWASP authentication/session cheat sheets.
- MDN cookies and CORS, Express 5, Node docs, TypeScript Handbook, javascript.info, and the ECMAScript specification.
