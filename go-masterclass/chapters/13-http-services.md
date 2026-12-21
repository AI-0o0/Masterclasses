# Chapter 13 — Building HTTP Services

## Title and overview

The standard library net/http package is enough to build a capable HTTP API. A service still needs clear route contracts, validation at the boundary, consistent errors, bounded resources, and a shutdown path. Go 1.22 added method-aware ServeMux patterns and path values, so small services can route without a third-party router. This chapter builds a JSON notes API and introduces OpenAPI as a contract that can be reviewed separately from handler code.

## Learning objectives

After this chapter you can:

- Route method and path patterns with Go 1.22+ ServeMux.
- Implement handlers that validate requests and return consistent JSON errors.
- Compose middleware for request IDs, logging, and recovery.
- Set server and client timeouts and cap request sizes.
- Test handlers and clients with httptest.
- Shut down an HTTP server gracefully within a deadline.
- Describe an API in OpenAPI and keep the contract aligned with implementation.

## Concepts

### 1. Routes and handlers

An http.Handler receives a ResponseWriter and Request. A HandlerFunc is an adapter that lets a function satisfy that interface. With Go 1.22+ ServeMux, patterns can include an HTTP method and a wildcard path segment. PathValue retrieves a matched segment. A route should have one clear method and response contract; avoid handlers that switch on method strings manually when method patterns express the behavior directly.

~~~go
package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"id": r.PathValue("id"), "title": "Quarterly close"})
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	response, err := server.Client().Get(server.URL + "/v1/notes/n-41")
	if err != nil { panic(err) }
	defer response.Body.Close()
	if _, err := io.Copy(os.Stdout, response.Body); err != nil { panic(err) }
}
~~~
Expected output when GET /v1/notes/n-41 is sent:

~~~text
{"id":"n-41","title":"Quarterly close"}
~~~

The test server binds only a local ephemeral port and closes through defer. A ResponseWriter should receive headers before WriteHeader, and WriteHeader should be called once. Routing is dispatch only; it does not validate the identifier.

> **Non-idiomatic:** Use one catch-all handler with a long switch over method and path strings.
>
> **Idiomatic:** Register narrow route patterns and delegate each to a small handler.

> **Why Go does it this way:** The standard router provides useful method and path matching without requiring a framework for common APIs.

> **Common mistakes:** Writing a body before setting Content-Type; writing multiple status codes; assuming a route match validates the identifier.

> **Idiomatic way:** Treat routing as dispatch, then validate path values and request data at the handler boundary.

#### Mid-chapter task 1 — Validate request bodies

**Description:** Add an endpoint for creating an order with a customer ID and integer-cent total.

**Requirements:** Reject malformed JSON, unknown fields, trailing JSON values, missing customer ID, and non-positive totals. Limit the request body to 16 KiB and return 413 when the limit is exceeded.

**Example input/output:** A valid request returns 201; an unknown field returns 400 with a JSON error object.

**Hint:** Wrap the body with http.MaxBytesReader and use Decoder.DisallowUnknownFields.

**Difficulty:** Medium.

**Reference:** [Task 1 solution](../solutions/ch13/task01/README.md).

### 2. JSON validation and consistent errors

A handler is a trust boundary. Limit body size before decoding, reject unknown fields when they indicate a client contract mistake, and validate semantic rules after decoding. JSON decoding alone does not make a request valid. Check that the decoder reaches EOF after the first value so appended JSON cannot be ignored. Keep internal errors for logs and return stable client-safe messages.

~~~go
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

type createNoteRequest struct { Title string; Body string }

func decodeCreateNote(w http.ResponseWriter, r *http.Request) (createNoteRequest, int, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request createNoteRequest
	if err := decoder.Decode(&request); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) { return createNoteRequest{}, http.StatusRequestEntityTooLarge, err }
		return createNoteRequest{}, http.StatusBadRequest, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) { return createNoteRequest{}, http.StatusBadRequest, errors.New("request must contain one JSON value") }
	request.Title = strings.TrimSpace(request.Title)
	if request.Title == "" { return createNoteRequest{}, http.StatusBadRequest, errors.New("title is required") }
	return request, http.StatusOK, nil
}

func main() {
	encoded, err := json.Marshal(createNoteRequest{Title: " Quarterly close ", Body: "close"})
	if err != nil { panic(err) }
	request := httptest.NewRequest(http.MethodPost, "/v1/notes", bytes.NewReader(encoded))
	decoded, _, err := decodeCreateNote(httptest.NewRecorder(), request)
	if err != nil { panic(err) }
	fmt.Println(decoded.Title)
}
~~~
Expected output:

~~~text
Quarterly close
~~~

A complete handler maps the returned status and error into one safe JSON error response. Never send raw database messages or stack traces to clients. Validation should be specific enough to fix a request without exposing secrets.

> **Tip:** Return one consistent error shape from every endpoint, such as an error code and a safe message.

> **Common mistakes:** Decoding without a size limit; accepting trailing bytes; using a decoder error as public response text; accepting unknown fields that change authorization intent.

> **Idiomatic way:** Decode once, validate explicitly, return a safe client error, and log internal context at the service boundary.

#### Mid-chapter task 2 — Propagate request identity

**Description:** Add request ID middleware to a handler and make the ID available to logging.

**Requirements:** Add the ID response header, store it in context using an unexported key type, and verify it in a downstream handler. Do not accept unbounded or arbitrary control characters from an incoming header.

**Example input/output:** A request receives X-Request-ID: req-1 and the handler sees the same value.

**Hint:** Use httptest.NewRecorder and inspect the response header and a value captured by the test handler.

**Difficulty:** Easy.

**Reference:** [Task 2 solution](../solutions/ch13/task02/README.md).

### 3. Middleware, server/client timeouts, and shutdown

Middleware wraps a handler and can add request IDs, logging, authentication, or recovery. Keep middleware order explicit because it changes which layers see a request and response. A request ID should be generated or validated once, returned in a header, and carried in context for logs. Context values are for request-scoped metadata, not optional parameters.

An HTTP server should set ReadHeaderTimeout, ReadTimeout, WriteTimeout, and IdleTimeout based on its traffic and handler behavior. Without limits, slow clients can hold resources. Clients should reuse an http.Client and its transport, set a timeout or request context deadline, and always close response bodies. Graceful shutdown stops accepting new connections and lets active handlers finish until a deadline expires.

~~~go
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
)

type requestIDKey struct{}

func requestIDs(next http.Handler) http.Handler {
	var sequence atomic.Uint64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := fmt.Sprintf("req-%d", sequence.Add(1))
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func main() {
	recorder := httptest.NewRecorder()
	handler := requestIDs(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "X-Request-ID:", r.Context().Value(requestIDKey{}))
	}))
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	fmt.Print(recorder.Body.String())
}
~~~
Expected output:

~~~text
X-Request-ID: req-1
~~~

The middleware example calls the handler without opening a listener. A server should also set time budgets and clients should reuse a timeout-configured instance.

~~~go
package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	server := &http.Server{Addr: ":8080", Handler: http.NewServeMux(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	client := &http.Client{Timeout: 5 * time.Second}
	fmt.Println("server timeouts configured:", server.ReadHeaderTimeout, server.IdleTimeout)
	fmt.Println("client timeout:", client.Timeout)
}
~~~

Expected output:

~~~text
server timeouts configured: 3s 1m0s
client timeout: 5s
~~~

In main, create a signal-aware context and call Server.Shutdown with a separate bounded context after cancellation. If Shutdown returns a deadline error, Close can force connections closed. Do not create a new client transport per request or call os.Exit from background workers.

> **Common mistakes:** Setting only a client timeout and forgetting response-body close; configuring WriteTimeout shorter than legitimate streams; treating Shutdown as a request cancellation mechanism.

> **Idiomatic way:** Set server-level budgets, propagate request contexts to dependencies, and give shutdown a deliberate grace period.

#### Mid-chapter task 3 — Set a client deadline

**Description:** Write a client helper that calls a local inventory endpoint with a request context deadline.

**Requirements:** Reuse an http.Client, close every response body, reject non-2xx status codes, and return context deadline errors without retrying indefinitely.

**Example input/output:** A fixture that delays beyond the deadline returns a timeout error; a 200 response decodes the inventory count.

**Hint:** httptest.Server can block on r.Context().Done so the test proves cancellation propagates.

**Difficulty:** Medium.

**Reference:** [Task 3 solution](../solutions/ch13/task03/README.md).

### 4. httptest and OpenAPI

Use httptest.NewRecorder when the contract can be tested at the handler boundary. Use httptest.NewServer when a real client transport, URL, cookies, or connection behavior matters. Test status, headers, and decoded response values rather than relying only on a body substring. OpenAPI describes paths, methods, schemas, and response codes. Keep the document in source control and validate it in CI; it complements tests but does not prove handler behavior.

~~~go
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func noteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"id": r.PathValue("id"), "title": "Quarterly close"})
}

func TestNoteRoute(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/notes/{id}", noteHandler)
	server := httptest.NewServer(mux)
	defer server.Close()
	response, err := server.Client().Get(server.URL + "/v1/notes/n-41")
	if err != nil { t.Fatal(err) }
	defer response.Body.Close()
	var result map[string]string
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil { t.Fatal(err) }
	if response.StatusCode != http.StatusOK || result["id"] != "n-41" { t.Fatalf("response = %d %#v", response.StatusCode, result) }
}
~~~

Expected output from go test:

~~~text
ok
~~~

A test server closes through defer, so its listener and resources are released. The client returned by server.Client uses the test server transport. OpenAPI examples should include the same error response shape and request-size limits that the service enforces.

## Chapter project — Notes REST API

### Overview and learning goals

Build an in-memory JSON REST service for notes. The project reinforces Go 1.22+ route patterns, handler boundaries, request validation, consistent errors, request IDs, body limits, server/client timeouts, graceful shutdown, httptest, and OpenAPI documentation.

### Functional requirements

1. GET /health returns 200 and a JSON object with status ok.
2. GET /v1/notes returns the current notes sorted by ID.
3. POST /v1/notes accepts title and body, returns 201 and a Location header.
4. GET /v1/notes/{id} returns one note or a 404 JSON error.
5. PUT /v1/notes/{id} replaces title and body or returns 404.
6. DELETE /v1/notes/{id} returns 204 or a 404 JSON error.
7. Reject unknown request fields, malformed JSON, trailing values, empty titles, and bodies over 64 KiB.
8. Include X-Request-ID on every response.
9. Provide OpenAPI 3.1 paths and schemas for all endpoints.

### Non-functional requirements

- Use only the standard library.
- Keep storage protected by a mutex and do not hold its lock while writing responses.
- Configure server header/read/write/idle timeouts and graceful shutdown.
- Return a stable JSON error object without stack traces or internal errors.
- Test handlers with httptest; no public network is required.
- Reuse an HTTP client in any outbound integration and set a request deadline.

### File structure

~~~text
ch13-notes-api/
├── go.mod
├── README.md
├── cmd/
│   └── notes/
│       └── main.go
├── notes/
│   ├── server.go
│   └── server_test.go
└── openapi.yaml
~~~

### File-by-file description

- go.mod declares example.com/masterclass/notes and Go 1.23 without third-party dependencies.
- README.md documents routes, request/response examples, run commands, timeouts, and graceful shutdown. It must not claim in-memory data persists across restarts.
- cmd/notes/main.go configures slog, creates the handler, starts the server, handles SIGINT/SIGTERM, and performs bounded shutdown. It must not contain note validation or storage rules.
- notes/server.go defines Note, API error output, the concurrency-safe in-memory store, route registration, validation, request-ID middleware, and handler constructors. It must not call os.Exit or read process flags.
- notes/server_test.go covers every route, invalid JSON, unknown fields, size limits, request IDs, not-found behavior, and concurrent store access. It must not use public network services or sleep-based synchronization.
- openapi.yaml describes all routes, schemas, status codes, request limits, and error responses. It must not document behavior that the handlers do not implement.

### Step-by-step build guide

1. Define Note and a store with a mutex, map, monotonic local ID, and CRUD methods.
2. Add the Go 1.22 method/path patterns and a health handler.
3. Implement one JSON response writer and one consistent error writer.
4. Add strict decoding with a 64 KiB MaxBytesReader and one-value EOF check.
5. Validate trimmed titles and maximum title/body lengths.
6. Add request-ID middleware and structured request logging without logging bodies.
7. Add httptest cases for create, list, get, update, delete, not found, and bad input.
8. Add the OpenAPI document and compare it against the route table.
9. Configure server timeouts and signal-driven Shutdown in cmd/notes.
10. Run the acceptance commands and test a scripted local HTTP session.

### Acceptance criteria

- go build ./..., go vet ./..., go test ./..., and go test -race ./... pass.
- GET /health returns 200 with status ok and X-Request-ID.
- Create then fetch returns the same note ID, title, and body.
- Unknown fields and trailing JSON return 400; oversized bodies return 413.
- Missing IDs return 404 with the shared error JSON shape.
- Multiple concurrent creates produce unique IDs and no race detector report.
- SIGTERM triggers bounded shutdown and active requests can finish within the grace period.
- OpenAPI includes all implemented route/method pairs.

### Stretch goals

- Add cursor pagination to GET /v1/notes.
- Add ETag and If-Match support for optimistic updates.
- Add persistent storage behind a small repository interface in the next database chapter.

**Reference solution:** [Notes API reference](../solutions/ch13/project/README.md).

## Recap

- ServeMux method/path patterns make routing explicit.
- A handler owns HTTP-specific validation and response mapping.
- Request body limits, strict decoding, and semantic validation are separate protections.
- Middleware order determines request and response behavior.
- Server and client timeouts protect different sides of a request.
- Graceful shutdown needs a bounded deadline.
- httptest supports handler and client tests without public services.
- OpenAPI documents the contract but must be checked against implementation.

## Self-check quiz

1. What Go version introduced method-aware ServeMux path patterns?
2. Why decode a second JSON value after the request object?
3. Where should request IDs be generated and exposed?
4. Why must an HTTP response body be closed?
5. What does graceful shutdown do before its deadline expires?

<details>
<summary>Answers</summary>

1. Go 1.22.
2. To verify there is no trailing JSON value or unexpected data after the first object.
3. In a single middleware layer, then in a response header and request context.
4. It releases transport resources and allows connection reuse.
5. It stops accepting new work and gives active handlers a chance to finish.

</details>

## Further reading

- [net/http package](https://pkg.go.dev/net/http)
- [Go 1.22 routing enhancements](https://go.dev/blog/routing-enhancements)
- [httptest package](https://pkg.go.dev/net/http/httptest)
- [OpenAPI Specification](https://spec.openapis.org/oas/latest.html)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)

