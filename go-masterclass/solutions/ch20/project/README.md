# Chapter 20 reference project

The complete capstone reference implementation is [`capstone/ledgerly`](../../../capstone/ledgerly/README.md). It matches the project tree in Chapter 20 and includes the API, worker, migrations, integration tests, Compose deployment, OpenAPI document, architecture records, threat model, and runbook.

Run the default unit checks with `go test ./...` from `capstone/ledgerly`, and run the isolated PostgreSQL integration with `go test -tags=integration ./tests/integration`.
