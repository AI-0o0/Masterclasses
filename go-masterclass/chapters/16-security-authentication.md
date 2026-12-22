# Chapter 16 — Security and Authentication

## Overview

Security begins at boundaries: parse untrusted input narrowly, verify identity, authorize each operation, and keep credentials out of logs and storage. This chapter builds a small authentication service with Argon2id password hashes, signed access tokens, rotating one-use refresh tokens, role checks, and bounded HTTP inputs. These primitives are useful, but they do not replace threat modeling, dependency review, or operational controls.

## Learning Objectives

- Hash passwords with a password-specific algorithm and compare them without leaking secrets.
- Validate JWT signing method, issuer, audience, and expiry.
- Rotate refresh tokens and make replay detectable.
- Separate authentication from role-based authorization.
- Bound request bodies and apply conservative CORS and rate-limit policies.
- Identify common API risks and run vulnerability checks.

## Concepts

### 1. Passwords need slow, salted hashes

Never store a password, a plain SHA-256 digest, or an encrypted password that can be recovered. Argon2id is a memory-hard password hashing choice. Store the algorithm parameters, a cryptographically random salt, and the derived hash. Tune parameters on deployment hardware; the example uses modest values so it runs quickly in a classroom.

~~~go
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/argon2"
)

func hashPassword(password string) string {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil { panic(err) }
	derived := argon2.IDKey([]byte(password), salt, 1, 64*1024, 2, 32)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=2$%s$%s", base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(derived))
}

func verifyPassword(password, salt string, expected []byte) bool {
	decoded, err := base64.RawStdEncoding.DecodeString(salt)
	if err != nil { return false }
	actual := argon2.IDKey([]byte(password), decoded, 1, 64*1024, 2, uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func main() {
	encoded := hashPassword("correct horse battery staple")
	fmt.Printf("algorithm=argon2id stored_plaintext=false salt_unique=%t\n", encoded != hashPassword("correct horse battery staple"))
}
~~~

Expected output:

~~~text
algorithm=argon2id stored_plaintext=false salt_unique=true
~~~

The project parser validates the complete encoded format before allocating Argon2 memory. Password verification must reject malformed or unexpectedly expensive parameters. bcrypt is a mature alternative, but it has a 72-byte input limit; document and enforce that boundary if you choose it.

> **Warning:** Password hashing is intentionally expensive. Rate-limit login attempts and cap concurrent hash work so an attacker cannot exhaust CPU or memory.
>
> **Common mistakes:** Using a general-purpose hash; reusing salts; accepting attacker-chosen work factors; logging credentials.
>
> **Idiomatic way:** Keep password hashing behind a small interface, store a versioned encoded hash, and make parameter upgrades explicit.

#### Mid-chapter task 1 — Review a password store

**Description:** Replace a plain SHA-256 password digest with a versioned Argon2id format.

**Requirements:** Generate a new random salt per user, reject malformed records, compare derived bytes in constant time, and validate password length before hashing.

**Example input/output:** Registering the same password twice prints two different records; both verify the password, and a wrong password fails.

**Hint:** Split the record into algorithm, parameters, salt, and hash before calling Argon2.

**Difficulty:** Medium.

**Reference:** [Task 1 solution](../solutions/ch16/task01/README.md).

### 2. Access tokens must be verified, not merely decoded

A JWT is a signed token format, not an encrypted secret container. Anyone holding it can read its claims. Keep claims minimal. Pin the allowed signing method and validate issuer, audience, and expiry. A valid signature alone does not prove that a token is still permitted after logout or key rotation.

~~~go
package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	key := []byte("local-demo-key-with-at-least-32-bytes")
	claims := jwt.RegisteredClaims{Issuer: "auth-demo", Subject: "user-42", Audience: []string{"notes-api"}, ExpiresAt: jwt.NewNumericDate(time.Unix(2_000_000_000, 0))}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	encoded, err := token.SignedString(key)
	if err != nil { panic(err) }
	parsed, err := jwt.ParseWithClaims(encoded, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 { return nil, fmt.Errorf("unexpected signing method") }
		return key, nil
	}, jwt.WithIssuer("auth-demo"), jwt.WithAudience("notes-api"), jwt.WithExpirationRequired())
	if err != nil { panic(err) }
	fmt.Printf("valid=%t subject=%s\n", parsed.Valid, parsed.Claims.(*jwt.RegisteredClaims).Subject)
}
~~~

Expected output:

~~~text
valid=true subject=user-42
~~~

Use short-lived access tokens and rotate signing keys with a documented key identifier strategy. If a deployment needs immediate revocation, use a server-side session/version check or short expiry; do not pretend a stateless token can be individually revoked by itself.

> **Non-idiomatic:** Decode claims with an unverified parser and trust the role field.
>
> **Idiomatic:** Validate the algorithm and registered claims, then look up current authorization state when the risk requires it.

#### Mid-chapter task 2 — Reject token confusion

**Description:** Harden a token parser for an internal orders API.

**Requirements:** Permit exactly the configured HMAC method; require issuer, audience, and expiration; reject expired, malformed, or wrong-audience tokens with the same public error.

**Example input/output:** A valid token prints accepted; an expired token prints unauthorized without exposing parser details.

**Hint:** Use jwt.ParseWithClaims options and test each failure as a table case.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch16/task02/README.md).

### 3. Authentication identifies; authorization decides

Authentication answers who is making a request. Authorization answers whether that identity may perform this operation on this resource. A role check must be applied at every sensitive route and must use a trusted identity from verified claims or a current membership lookup, never a request body field.

~~~go
package main

import (
	"fmt"
	"net/http"
)

type Principal struct { UserID, Role string }

func requireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := r.Context().Value(principalKey{}).(Principal)
		if !ok || principal.Role != role { http.Error(w, "forbidden", http.StatusForbidden); return }
		next.ServeHTTP(w, r)
	})
}

type principalKey struct{}

func main() {
	protected := requireRole("auditor", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	fmt.Printf("audit_route_wrapped=%t\n", protected != nil)
}
~~~

Expected output:

~~~text
audit_route_wrapped=true
~~~

Real systems often authorize a permission such as accounts:read rather than a single role string. Roles map to permissions, and tenant/resource ownership is checked separately. A customer role in organization A must not see organization B's data.

> **Warning:** A correctly authenticated user can still be unauthorized for a particular tenant or object.
>
> **Idiomatic way:** Put a typed principal in request context at the authentication boundary; pass explicit tenant and resource identifiers into the service authorization check.

### 4. Bound untrusted HTTP input and browser access

Input validation starts with structural limits: maximum body bytes, strict JSON fields, reasonable string lengths, and deadlines. CORS controls which browser origins may read responses; it is not authentication and does not block non-browser clients. Rate limiting should be enforced at a trusted edge and, when needed, by per-account application policy.

~~~go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type request struct { Email string `json:"email"` }

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input request
		if err := decoder.Decode(&input); err != nil || !strings.Contains(input.Email, "@") { http.Error(w, "invalid request", http.StatusBadRequest); return }
		w.WriteHeader(http.StatusNoContent)
	})
	fmt.Printf("strict_json_handler=%t body_limit=1024\n", handler != nil)
}
~~~

Expected output:

~~~text
strict_json_handler=true body_limit=1024
~~~

Configure explicit allowed origins, methods, and headers; never reflect arbitrary Origin values while enabling credentials. Add server read-header and idle timeouts. Avoid error responses that disclose whether an email exists or which validation step failed during login.

#### Mid-chapter task 3 — Make an account endpoint safer

**Description:** Harden a registration endpoint against oversized input and ambiguous errors.

**Requirements:** Limit the body to 4 KiB, reject unknown JSON fields and trailing values, normalize email for lookup, and return a generic login failure message.

**Example input/output:** A 5 KiB request returns 413; a body containing an extra field returns 400.

**Hint:** After decoding one JSON value, decode again and require io.EOF.

**Difficulty:** Medium.

**Reference:** [Task 3 solution](../solutions/ch16/task03/README.md).

### 5. Secrets and dependency risk are operational concerns

Load signing and encryption keys from a secret manager or protected environment injection. Keep them out of source control, images, logs, crash dumps, and sample configs. Rotate with an overlap window: sign with the active key and temporarily verify with old keys. Run govulncheck against reachable code paths, update dependencies, and review security advisories.

~~~go
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	key := strings.TrimSpace(os.Getenv("AUTH_SIGNING_KEY"))
	if len(key) < 32 { fmt.Println("startup rejected: signing key must contain at least 32 bytes"); return }
	fmt.Printf("signing_key_configured=true length=%d\n", len(key))
}
~~~

Expected output with AUTH_SIGNING_KEY=local-development-key-at-least-32-bytes:

~~~text
signing_key_configured=true length=39
~~~

Review the OWASP API Security Top 10 for broken object-level authorization, authentication failures, resource consumption, security misconfiguration, and unsafe consumption of APIs. Use TLS, secure cookie settings when browser sessions are used, CSRF protections for cookie-authenticated state changes, and a documented incident response path.

> **Tip:** govulncheck reports known vulnerabilities affecting packages and call paths; a clean scan is useful evidence, not a proof that the application is secure.

## Chapter Project — Authentication Service

### Overview and learning goals

Build a runnable HTTP service with registration, login, refresh-token rotation, a protected profile route, and an auditor-only route. It reinforces password hashing, claim validation, role checks, strict input handling, and token lifecycle design. The reference uses an in-memory store so it remains self-contained; production persistence and distributed rate limiting are stretch work.

### Functional requirements

1. POST /v1/auth/register validates email and password and returns 201 without returning a password hash.
2. POST /v1/auth/login returns a short-lived access token and a one-time refresh token; invalid credentials return the same 401 body.
3. POST /v1/auth/refresh atomically consumes the presented token and issues a replacement pair; replay returns 401.
4. GET /v1/me requires a valid access token and returns the verified user ID and role.
5. GET /v1/audit requires the auditor role and otherwise returns 403.
6. Every JSON endpoint rejects oversized bodies, unknown fields, and trailing JSON values.

### Non-functional requirements

- Passwords use salted Argon2id hashes; access JWTs validate method, issuer, audience, and expiry.
- Refresh tokens are random, stored only by SHA-256 digest, and consumed once under a mutex.
- No credentials or bearer tokens appear in logs or error messages.
- Unit and handler tests cover success, invalid credentials, token tampering, expiry, refresh replay, and role denial.
- The README clearly states that memory storage is not durable or horizontally shared.

### File structure

~~~text
auth-service/
├── README.md
├── go.mod
├── cmd/authd/main.go
└── internal/
    ├── auth/
    │   ├── service.go
    │   ├── service_test.go
    │   └── token.go
    └── httpapi/
        ├── server.go
        └── server_test.go
~~~

### File-by-file description

- README.md: setup, routes, threat boundaries, and memory-store limitation; no secrets.
- go.mod: Go 1.23 module and jwt/v5 plus x/crypto dependencies; no unrelated frameworks.
- cmd/authd/main.go: key/config loading, server construction, signal-aware graceful shutdown; no password or token logic.
- internal/auth/service.go: user registration, credential verification, and refresh rotation; no HTTP types.
- internal/auth/service_test.go: table-driven auth lifecycle tests; no external network.
- internal/auth/token.go: password record encoding and JWT issue/verify helpers; no HTTP responses.
- internal/httpapi/server.go: strict JSON handlers, principal context, and role middleware; no persistence internals.
- internal/httpapi/server_test.go: httptest route and authorization cases; no sleeps or public services.

### Step-by-step build guide

1. Define User, Role, and an Auth service interface. Decide which errors are safe for public responses.
2. Add password hashing and verification with fixed parameters and versioned records.
3. Add JWT issue/verify helpers with issuer, audience, expiry, and an allowed method.
4. Add random opaque refresh tokens; store only their digest and consume them atomically.
5. Build the HTTP boundary with a body limit and one strict decoder helper.
6. Add middleware that injects a typed Principal and checks role plus route permissions.
7. Write table-driven service tests, then httptest coverage for malformed input and denial paths.
8. Add bounded server timeouts and graceful shutdown; verify no secret is logged.

### Acceptance criteria

~~~bash
go test ./...
go test -race ./...
go vet ./...
go run ./cmd/authd
~~~

Register and login return a token pair; /v1/me accepts the access token; refresh succeeds once and replay fails; auditor access is denied to customer; malformed/oversized JSON is rejected. The starter is in [projects/ch16-auth-service](../projects/ch16-auth-service/README.md); the reference is in [solutions/ch16/project](../solutions/ch16/project/README.md).

### Stretch goals

- Replace the memory store with PostgreSQL and transactional refresh-token rotation.
- Add per-account login rate limits and email verification without user enumeration.
- Add signing-key IDs and a dual-key rotation test.

## Recap

- Store salted password hashes, never recoverable passwords.
- Treat a JWT as readable signed data; verify all expected claims and its method.
- Rotate opaque refresh tokens and store only digests.
- Authenticate once, then authorize each operation and tenant resource.
- Bound request size, decoding, time, and authentication work.
- Keep secrets outside source and logs; scan and update dependencies.

## Self-check quiz

1. Why is SHA-256 alone unsuitable for password storage?
2. What does a JWT signature protect, and what does it not hide?
3. Why should refresh tokens be rotated and stored as digests?
4. What is the difference between authentication and authorization?
5. Does CORS prevent curl or a malicious server from calling an API?

<details>
<summary>Answers</summary>

1. It is intentionally fast, making offline guessing cheap; use a salted password-hashing algorithm with tuned work factors.
2. It detects claim modification when verified with the right key; the payload remains readable.
3. One-use rotation limits replay, while a digest prevents a database reader from directly using the bearer token.
4. Authentication establishes identity; authorization decides access to a specific action and resource.
5. No. CORS is a browser response policy, not API authentication or network access control.

</details>

## Further reading

- [Go documentation](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Blog](https://go.dev/blog/)
- [Go Proverbs](https://go-proverbs.github.io/)
- [golang.org/x/crypto/argon2](https://pkg.go.dev/golang.org/x/crypto/argon2)
- [golang-jwt/jwt v5](https://pkg.go.dev/github.com/golang-jwt/jwt/v5)
- [OWASP API Security Top 10](https://owasp.org/API-Security/)
- [govulncheck](https://go.dev/doc/security/vuln/)
