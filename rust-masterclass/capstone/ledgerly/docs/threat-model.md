# Ledgerly threat model

Assets: money balances, credentials, refresh digests, webhook secrets, tenant data, and audit history. Trust boundaries: client/API, service/domain, database, broker, webhook destinations, and operators. Required mitigations include tenant predicates, Argon2, token rotation, encrypted secrets, HMAC, SSRF validation, rate limits, size limits, immutable postings, and audit evidence.
