# Streaming log pipeline reference

Input uses one JSON object per line with timestamp, service, level, and optional latency_ms. Invalid JSON or missing required fields increments invalid. Oversized lines and reader errors stop processing. Processing uses bounded channels and x/sync/errgroup v0.12.0; its go.mod requires Go 1.23.0.

~~~bash
printf '%s\n' '{"timestamp":"2026-04-10T12:00:00Z","service":"ledger","level":"info"}' '{"timestamp":"2026-04-10T12:01:00Z","service":"ledger","level":"error"}' 'not-json' | go run ./cmd/logpipe -workers 2
~~~

The summary reports total 3, invalid 1, service ledger 2, and levels info 1/error 1. Use go test -race ./... to exercise the pipeline concurrently.
