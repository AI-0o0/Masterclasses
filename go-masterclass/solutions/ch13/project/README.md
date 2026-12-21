# Notes REST API reference

The in-memory service uses Go 1.22+ method-aware ServeMux routes. Request bodies are capped at 64 KiB, decoded strictly, and returned through one safe error shape. The store is concurrency-safe; data is lost when the process exits.

~~~bash
go test ./...
go test -race ./...
go run ./cmd/notes
~~~

In another terminal, check liveness and create a note:

~~~bash
curl -i http://localhost:8080/health
curl -i -X POST http://localhost:8080/v1/notes -H 'Content-Type: application/json' -d '{"title":"Quarterly close","body":"Review settlement file"}'
~~~

The service sets X-Request-ID on every response. Send SIGINT or SIGTERM to stop accepting connections and allow active requests up to ten seconds to finish.
