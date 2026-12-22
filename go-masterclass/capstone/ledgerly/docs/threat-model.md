# Ledgerly threat model

## Assets

Tenant identity and membership, password verifiers, JWT signing key, webhook encryption key, account projections, immutable postings, idempotency responses, audit records, and outbox events.

## Trust boundaries and actors

External clients are untrusted. The HTTP process validates request size, JSON shape, identity, tenant membership, role, ownership, and per-process request rate. PostgreSQL and NATS are trusted infrastructure but are network dependencies. Webhook destinations are untrusted server-side targets. Operators and deploy pipelines are privileged.

## Main abuse cases and controls

- Cross-tenant ID guessing: include organization ID in every repository lookup and test a foreign tenant's 404.
- Transfer replay or changed payload: tenant/route/key uniqueness, fingerprint check, transaction advisory lock, and stored response.
- Concurrent overdraft: stable ordered row locks and checked projection updates in one transaction.
- Password guessing/resource exhaustion: Argon2id, bounded login requests, two in-flight hash slots, and an edge rate limit requirement.
- JWT algorithm confusion: pin HS256 and require issuer, audience, expiry, subject, organization, and role.
- Refresh replay: opaque random token, digest-only storage, row-locked atomic consume and replacement.
- SQL injection: pgx parameters and no string-built user values.
- Oversized JSON: MaxBytesReader and server header/body deadlines.
- Metric cardinality: route templates and status/method labels only.
- Webhook SSRF: HTTPS-only URLs, reject local/private/link-local DNS answers at validation and dial time, disable redirects, use a timeout. Add network egress policy and DNS monitoring in deployment.
- Webhook secret disclosure: AES-GCM ciphertext at rest, key outside database, HMAC signing, no secret logs.
- Ledger tampering: DB trigger blocks posting update/delete; use separate DB roles with least privilege in production and verify backups.
- Broker duplicates: stable event IDs, JetStream deduplication window, idempotent consumers.

## Residual risks

The example rate limiter is process-local and keyed by socket peer; a reverse proxy requires a carefully configured trusted client-IP boundary and a distributed limiter. The Compose credentials are development-only. Secret rotation, role-change revocation, MFA, account recovery, legal controls, transaction monitoring, penetration testing, database permission separation, egress policy, and hardware-backed key management need production design and review. A clean test or vulnerability scan is not a security certification.
