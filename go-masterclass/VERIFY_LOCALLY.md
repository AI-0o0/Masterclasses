# Verify locally

Run these from the `go-masterclass/` folder.

## Quick check

```bash
make check
```

This runs format, build, vet, test, race, vulnerability, link, and snippet
checks across modules, as described in the README.

## Per module

```bash
gofmt -l .
go vet ./...
go test ./...
go test -race ./...   # concurrent programs
go build ./...
```

## Integration tests

Integration tests are opt-in. They need Docker or a configured native
PostgreSQL service. Start the service described in the chapter you are
verifying, set the connection environment variables that chapter names, then
run the module tests. Stop and remove the containers or test database when
you finish so the next run starts clean.
