# Bounded URL checker reference

The checker uses a fixed worker pool, preserves argument order, uses request contexts, and tests only against httptest servers. A non-2xx response is a failed check. The CLI takes a worker count, request timeout, and URLs.

~~~bash
go test ./...
go test -race ./...
go run ./cmd/urlcheck -workers 4 -timeout 3s https://example.com
~~~

The final command is a manual network demonstration and is not part of automated acceptance. In restricted environments, mark that live network check unverified; the local fixture tests remain authoritative.
