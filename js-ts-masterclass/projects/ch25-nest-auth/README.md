# Chapter 25 project: Nest authentication and authorization

Build an access-token guard and role guard with jose, Nest metadata, Reflector, and a throttler module.

## Functional requirements

1. Verify bearer tokens with an explicit HS256 allowlist, issuer, audience, and expiry.
2. Attach a verified principal with user, tenant, and role claims to the request.
3. Protect GET /v1/audit-logs with authentication and admin/auditor role policy.
4. Reject missing, expired, and malformed tokens.
5. Configure a bounded global throttling policy.

## Non-functional requirements

Do not trust role values from request bodies. Tenant access must also be checked against server-side membership and resource ownership. Use a real secret from validated configuration in deployments; the project secret is test-only. Refresh-token storage/rotation must persist only digests and be transactional.

## File structure

```text
ch25-nest-auth/
├── package.json
├── tsconfig.json
├── src/
│   ├── app.module.ts
│   ├── audit.controller.ts
│   ├── auth.module.ts
│   ├── auth.ts
│   ├── authorization.ts
│   └── throttling.module.ts
└── test/
    └── auth.e2e.test.js
```

## File-by-file contract

- package.json: Nest, jose, throttler, Jest, and scripts.
- tsconfig.json: strict NodeNext and Nest legacy-decorator settings.
- src/auth.ts: exports Role, Principal, AUTH_SECRET, and TokenService issue/verify methods. It must not read headers.
- src/authorization.ts: exports Roles, Public, CurrentPrincipal, AccessTokenGuard, and RolesGuard. It must not authorize from unverified token bytes.
- src/audit.controller.ts: exports a role-protected endpoint. It must not determine tenant identity from the query string.
- src/auth.module.ts: composes guards, token service, secret token, and throttler. The hard-coded secret is test-only.
- src/throttling.module.ts: exports ThrottlingModule and registers a bounded global guard. Jest's ESM runtime is not used to load this module in the route tests.
- src/app.module.ts: imports AuthModule only.
- test/auth.e2e.test.js: HTTP role and expiry tests. It must not print bearer values.

## Build guide

1. Validate the token secret through ConfigModule before application startup.
2. Issue short-lived access tokens with explicit issuer, audience, algorithm, and expiry.
3. Verify the token in an authentication guard and attach only verified principal claims.
4. Add @Roles and a Reflector-backed authorization guard.
5. Resolve tenant membership and resource ownership from a repository port before sensitive actions.
6. Add refresh-token rotation, digest storage, replay detection, and cookie/CSRF policy.
7. Apply throttling to login, refresh, and expensive endpoints.

## Acceptance criteria

```bash
npm install
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All commands pass with two Jest e2e tests. Persistent refresh rotation and tenant membership lookups remain application extensions.

## Stretch goals

- Add @Public metadata and a global auth guard.
- Replace the hard-coded test secret with validated ConfigService input.
- Add a refresh-token repository with family revocation and concurrency tests.
