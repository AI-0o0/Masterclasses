# Authentication Service — reference project

Run with Go 1.23 and set AUTH_SIGNING_KEY to at least 32 bytes. Example:

~~~bash
AUTH_SIGNING_KEY=local-development-key-at-least-32-bytes go run ./cmd/authd
~~~

The service exposes register, login, refresh, current-user, and auditor routes. Registration creates customer users. For a local role demonstration, call PromoteToAuditor from a test or add a separately authenticated administrative workflow; never expose an unauthenticated promotion endpoint.

The reference is deliberately in-memory. It demonstrates the protocol and concurrency invariant but loses users and refresh sessions at restart and does not share state between replicas. Production systems need a database transaction for refresh rotation, a real secret manager, multi-dimensional rate limits, TLS at a trusted proxy, key rotation, audit events, and durable account roles.

Run go test ./... and go test -race ./.... The tests cover password storage, invalid login equivalence, claim verification, one-use refresh rotation, simultaneous replay, input limits, and route authorization.
