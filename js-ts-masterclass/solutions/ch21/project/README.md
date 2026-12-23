# Chapter 21 project: authentication and security boundaries

Build framework-free primitives for password authentication and authorization. The HTTP layer can later call these functions from an Express or Nest guard.

## Functional requirements

1. Hash passwords with Argon2id and verify them without storing plaintext.
2. Reject passwords below the stated policy before hashing.
3. Issue short-lived HS256 access tokens and verify only the allow-listed algorithm.
4. Validate redirect destinations against HTTPS and an explicit host allowlist.
5. Classify retryable statuses and check role membership without trusting a client-provided role.

## Non-functional requirements

Keep secrets outside source control, use a key with sufficient entropy, store refresh-token digests rather than raw refresh tokens, rotate refresh tokens and detect replay, and test authorization independently from authentication. This workspace does not persist sessions or contact a network service.

## File structure

```text
ch21-auth-security/
├── package.json
├── tsconfig.json
├── src/
│   ├── auth.ts
│   └── security.ts
└── test/
    └── auth.test.ts
```

## File-by-file contract

- package.json: Argon2, jose, scripts, and development tooling.
- tsconfig.json: strict NodeNext settings.
- src/auth.ts: exports password and JWT functions. It must not read request objects or write cookies.
- src/security.ts: exports redirect, role, and retry policy functions. It must not decode untrusted JWT claims without verification.
- test/auth.test.ts: deterministic policy tests and real Argon2 hashing. It must not print password or token values.

## Build guide

1. Define password policy and hash with Argon2id.
2. Issue access tokens with an explicit algorithm, subject, issued-at, and expiry.
3. Store refresh-token digests with a family identifier, rotation counter, expiry, and revoked-at field.
4. Add a guard that loads authorization from verified claims and server-side membership data.
5. Add rate limits, request-size limits, CSRF defenses for cookie auth, and SSRF validation for outbound URLs.

## Acceptance criteria

```bash
npm install
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All commands pass with five tests. The hash value is intentionally random and is asserted by structure rather than an invented literal.

## Stretch goals

- Add rotating refresh tokens backed by an in-memory digest store and replay detection.
- Add a signed double-submit CSRF token for cookie-based sessions.
- Add a constant-time comparison test for webhook signatures.
