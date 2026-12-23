# Chapter 19 — Shipping Go

## Overview

A Go service is ready to ship when it is reproducible, observable, secure by default, and easy to roll forward or back. This chapter packages a service in a multi-stage non-root container, runs local dependencies with Compose, automates checks with Make and GitHub Actions, and introduces releases and Kubernetes probes.

## Learning Objectives

- Build a small static Go binary in a multi-stage Docker image.
- Run as a non-root user and keep runtime images small.
- Use Compose for a repeatable local service stack.
- Automate formatting, tests, lint, build, and vulnerability checks in CI.
- Embed version metadata and publish semantic releases.
- Explain basic Kubernetes deployment, probes, resources, and rollout behavior.

## Concepts

### 1. Reproducible build metadata

Use linker flags to embed the release version and commit. Keep the default values useful for local builds and make CI provide immutable values.

~~~go
package main

import "fmt"

var version = "dev"
var commit = "unknown"

func main() { fmt.Printf("version=%s commit=%s\n", version, commit) }
~~~

Expected output: version=dev commit=unknown.

Build with go build -ldflags "-X main.version=1.4.0 -X main.commit=abc123" and verify the binary reports both values. Pin a Go toolchain in CI and use go.sum for dependency integrity. Reproducibility also depends on build context, timestamps, and the compiler version.

> **Why Go does it this way:** Explicit values and ordinary functions keep this behavior inspectable with the standard toolchain.

> **Common mistakes:** Ignoring boundary errors and treating local measurements or deployment defaults as production guarantees.

> **Idiomatic way:** Keep the implementation simple, exercise its failure path, and record evidence for the decision.

#### Mid-chapter task 1 — Add release identity

**Description:** Add a version command to a service CLI.

**Requirements:** Print version, commit, and build date; keep local defaults; inject metadata through Makefile variables.

**Example input/output:** A local build prints version=dev commit=unknown.

**Hint:** Declare package-level string variables and use -ldflags -X.

**Difficulty:** Easy.

**Reference:** [Task 1](../solutions/ch19/task01/README.md).

### 2. Multi-stage images and Compose

Compile in a Go builder image, copy only the binary and CA roots into a small runtime, set a fixed non-root user, and use an exec-form entrypoint. Do not copy source, .git, credentials, or local build output into the final image. A .dockerignore is part of the build security boundary.

~~~go
package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	server := &http.Server{Addr: ":8080", Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	fmt.Printf("listener=%s bounded_timeouts=%t\n", server.Addr, server.ReadHeaderTimeout > 0 && server.IdleTimeout > 0)
}
~~~

Expected output: listener=:8080 bounded_timeouts=true.

In real startup, also set write/read timeouts appropriate to streaming, configure graceful shutdown, and expose health/readiness routes. Compose gives developers a named local network and health checks; it is not a production scheduler.

#### Mid-chapter task 2 — Harden a container

**Description:** Containerize an API with a database dependency.

**Requirements:** Multi-stage build, non-root final user, health check, small build context, Compose dependency health, and no baked credentials.

**Example input/output:** docker compose up --build starts the API and reports ready after its database is healthy.

**Hint:** Use a separate runtime stage and a .dockerignore file.

**Difficulty:** Medium.

**Reference:** [Task 2](../solutions/ch19/task02/README.md).

### 3. CI should test the artifact you ship

CI should run gofmt checks, go vet, unit/race tests, build, lint, and govulncheck. Cache modules for speed, but never make correctness depend on a cache. Test the same Go version declared by the course floor; add a second version only when compatibility is a maintained promise.

~~~go
package main

import (
	"fmt"
	"os"
)

func main() {
	if err := os.WriteFile("build-info.txt", []byte("pipeline=go\n"), 0600); err != nil { panic(err) }
	info, err := os.ReadFile("build-info.txt")
	if err != nil { panic(err) }
	fmt.Printf("artifact_bytes=%d\n", len(info))
}
~~~

Expected output: artifact_bytes=12.

The workflow should fail on any required check. A release job should run only after checks pass and should publish immutable tags and checksums. Never expose repository secrets to untrusted fork pull requests.

#### Mid-chapter task 3 — Diagnose a CI failure

**Description:** Make a deliberately failing test report enough context to fix it.

**Requirements:** Preserve logs, show the exact command and Go version, distinguish flaky from deterministic failure, and make CI fail closed.

**Example input/output:** The job summary names the failing package and test and includes the command used.

**Hint:** Store verbose test logs as artifacts and keep the original exit code.

**Difficulty:** Medium.

**Reference:** [Task 3](../solutions/ch19/task03/README.md).

### 4. Releases and Kubernetes basics

Use semantic versioning for public compatibility: patch for backward-compatible fixes, minor for backward-compatible features, and major for incompatible API changes. Kubernetes Deployment manages replicas and rolling updates. Configure startup, liveness, and readiness probes for different purposes; set CPU/memory requests and limits from measurements. A readiness failure removes a pod from service, while a liveness failure may restart it.

> **Warning:** A liveness probe that fails whenever the database is briefly unavailable can restart every replica and turn a partial outage into a full outage.

Kubernetes is not a substitute for schema migration discipline, backups, secrets management, capacity planning, or an incident runbook. Keep deployment manifests explicit and use a rollout/rollback procedure that has been exercised.

### 5. The Dockerfile, line by line

Section 2 stated the rules; here is a complete image definition that follows them, with the reasoning attached to each choice so you can adapt it instead of copying blindly.

~~~dockerfile
# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION:-dev}" \
    -o /out/service ./cmd/service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/service /service
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/service"]
~~~

Copying go.mod and go.sum before the source keeps the dependency layer cached when only code changes, which is most builds. CGO_ENABLED=0 produces a static binary that runs on a distroless base with no shell, no package manager, and almost nothing for an attacker to use. The -trimpath flag removes local file paths from the binary, so stack traces do not leak your build machine layout and builds become reproducible. The exec-form ENTRYPOINT makes the Go process PID 1, so SIGTERM from the orchestrator reaches your graceful shutdown code instead of a shell that swallows it.

Two honest tradeoffs. Distroless has no shell, so debugging inside the container means attaching tools from outside or shipping a debug variant; that inconvenience is the security benefit viewed from the other side. And a static binary cannot use cgo-based resolvers or plugins; if a dependency needs cgo, switch the runtime base to a minimal glibc image and say so in the README.

Pair the Dockerfile with a .dockerignore that excludes .git, local binaries, test output, and any .env file. The build context is uploaded to the builder; anything in it can end up in a layer if a later COPY is careless, so treat the ignore file as part of the security boundary, not housekeeping.

### 6. Graceful shutdown is part of shipping

A deploy sends SIGTERM and then SIGKILL after a grace period. A service that ignores the first signal drops in-flight requests on every release. The pattern is small: listen for the signal, stop accepting new work, let active handlers finish within a deadline, then exit.

~~~go
package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func serve(ctx context.Context, server *http.Server) error {
	errs := make(chan error, 1)
	go func() { errs <- server.ListenAndServe() }()
	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	server := &http.Server{Addr: "127.0.0.1:0", ReadHeaderTimeout: 5 * time.Second}
	fmt.Printf("shutdown_clean=%t\n", serve(ctx, server) == nil)
}
~~~

Expected output: shutdown_clean=true.

In production the context comes from signal.NotifyContext with SIGINT and SIGTERM. Readiness should start failing as soon as shutdown begins, so the load balancer stops sending new requests while existing ones drain; liveness must keep succeeding, or the orchestrator restarts the pod mid-drain. That distinction is the practical payoff of the probe rules in Section 4.

### 7. CI that mirrors local commands

The workflow below runs the same checks a developer runs through the Makefile, so "works on my machine" and "green in CI" mean the same thing. Pin action versions, set a timeout so a hung job fails instead of burning minutes, and keep permissions read-only unless a job publishes artifacts.

~~~yaml
name: ci
on:
  push:
    branches: [main]
  pull_request:
permissions:
  contents: read
jobs:
  check:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
          cache: true
      - name: Format check
        run: test -z "$(gofmt -l .)"
      - name: Vet and test
        run: |
          go vet ./...
          go test -race ./...
      - name: Build
        run: go build ./...
      - name: Vulnerability scan
        run: go run golang.org/x/vuln/cmd/govulncheck@latest ./...
~~~

Order matters for feedback speed: formatting and vet fail in seconds, tests take longer, and the vulnerability scan needs the network. A release job belongs in a separate workflow triggered by tags, publishing the image and checksums only after the check job passes on that exact commit. Never rebuild from a moving branch for a release; tag first, then build the tag.

### 8. Configuration, secrets, and migrations at deploy time

Twelve-factor configuration is simple to state: everything that differs between environments arrives through environment variables or mounted files, validated at startup with a clear error naming the missing variable. A service that starts with a default database password is not convenient; it is an incident waiting for a forgotten override. Fail fast, before opening the listener, so the orchestrator reports a crash loop with a readable reason instead of routing traffic to a misconfigured pod.

Secrets follow the same path with stricter handling: injected by the platform, never baked into the image, never printed in logs or startup banners, and rotatable without a code change. If a secret appears in a log line, treat it as compromised and rotate it; deleting the log is not remediation.

Database migrations are the deploy step most likely to break rollback. Prefer expand-and-contract: first deploy adds the new column or table while old code still works, then code starts using it, then a later deploy removes the old shape. Each step is reversible, and the previous binary can run against the intermediate schema. A migration that renames a column in one step makes the old binary crash, which turns a bad deploy into a restore-from-backup event. Ledgerly's numbered migrations in the capstone follow this discipline.

### 9. A release checklist you can reuse

Before tagging: changelog entry written, version bumped by the semantic rules, migrations reviewed for expand-and-contract safety, and the rollback target identified by tag. During rollout: watch error rate and latency against the previous version, confirm readiness on new pods before old ones drain, and keep the previous image available. After rollout: verify the version endpoint reports the new build, check dashboards for the first traffic peak, and record anything surprising in the runbook while it is fresh.

Rollback is a procedure, not a hope. Practice it on staging: deploy, roll back, confirm the old version serves and the schema still accepts it. The first time you run the procedure should not be during an incident.

## Chapter Project — Containerized Service with CI

### Overview and learning goals

Ship a minimal health-report service with version metadata, a hardened container, a local Compose setup, and CI that runs the same checks as the repository scripts.

### Functional requirements

1. GET /health returns 200 with status ok.
2. GET /version returns embedded version, commit, and build date.
3. The process handles SIGTERM with a bounded graceful shutdown.
4. docker compose up --build starts the service and health checks pass.
5. CI runs formatting, vet, test, race, build, golangci-lint, and govulncheck.

### Non-functional requirements

The final container is non-root, contains no source tree, uses a multi-stage build, and has no secrets. Go modules use Go 1.23. Compose service health is checked before dependent services start.

### File structure

~~~text
shippable-service/
├── README.md
├── go.mod
├── Dockerfile
├── docker-compose.yml
├── .dockerignore
├── .golangci.yml
├── Makefile
├── cmd/service/main.go
├── internal/httpapi/server.go
├── internal/httpapi/server_test.go
├── .github/workflows/ci.yml
└── deploy/kubernetes/deployment.yaml
~~~

### File-by-file description

- README.md: local, CI, build, release, and rollback instructions; no secrets.
- go.mod: module path and Go 1.23 floor; no unnecessary runtime dependencies.
- Dockerfile: builder and non-root runtime stages; no credentials.
- docker-compose.yml: local API service and health check; no production passwords.
- .dockerignore: excludes VCS, local files, and secrets from build context.
- .golangci.yml: bounded, documented lint rules; no disabled-all config.
- Makefile: fmt/check/test/build/image targets; no hidden production deployment.
- cmd/service/main.go: metadata, listener, and graceful shutdown wiring.
- internal/httpapi/server.go: health/version route behavior; no environment reads.
- internal/httpapi/server_test.go: local handler tests.
- .github/workflows/ci.yml: Go setup, quality checks, lint, and vulnerability scan.
- deploy/kubernetes/deployment.yaml: Deployment, non-root security context, resources, and probes; no secret values.

### Step-by-step build guide

1. Add handlers and test their status and JSON bodies.
2. Add version variables and linker-flag build metadata.
3. Add server timeouts and graceful shutdown.
4. Build the multi-stage image locally and inspect its user and contents.
5. Add Compose health checks and run the complete local smoke flow.
6. Add Make targets that invoke the same Go commands developers run locally.
7. Add CI lint, test, race, build, and vulnerability jobs.
8. Add Kubernetes probes and resource placeholders based on measured usage.
9. Document semantic tag, release artifact, and rollback procedure.

### Acceptance criteria

~~~bash
make check
docker compose up --build -d
curl -fsS http://localhost:8080/health
curl -fsS http://localhost:8080/version
docker compose down
~~~

Starter: [projects/ch19-shipping](../projects/ch19-shipping/README.md). Reference: [solutions/ch19/project](../solutions/ch19/project/README.md).

### Stretch goals

- Publish a signed container image and checksum file on tags.
- Add a read-only root filesystem and a writable tmpfs only where needed.
- Add a Kubernetes Service and a rollout smoke test.

> **Tip:** Preserve the exact verification command and environment with the result.

> **Go Proverb:** Clear is better than clever.

## Recap

- Embed release identity and pin the toolchain.
- Use multi-stage non-root images and a strict build context.
- Compose is for repeatable local development.
- CI should fail on formatting, test, lint, build, and vulnerability errors.
- Version APIs deliberately and practice rollback.
- Keep readiness and liveness policies distinct.
- Exec-form entrypoint plus graceful shutdown makes deploys drain instead of drop.
- CI mirrors local Makefile commands, pinned and read-only by default.
- Expand-and-contract migrations keep rollback possible.
- Practice rollback before an incident needs it.

## Self-check quiz

1. Why use a multi-stage image?
2. What security benefit does a non-root container user provide?
3. Why should liveness avoid depending on a remote database?
4. Which semantic version component changes for an incompatible API?
5. Should a pull request from an untrusted fork receive deployment secrets?
6. Why must the entrypoint be exec form for graceful shutdown to work?
7. A migration renames a column in one step. Why does that break rollback, and what replaces it?

<details><summary>Answers</summary>

1. It keeps compilers and source out of the runtime image and reduces image contents.
2. It limits privileges if the process or container is compromised.
3. Dependency outages can cause restart storms without fixing the dependency.
4. The major version.
5. No.
6. The Go process becomes PID 1 and receives SIGTERM directly; a shell wrapper can swallow the signal.
7. The previous binary expects the old name and crashes against the new schema. Expand-and-contract adds the new shape, migrates code, then removes the old shape in a later deploy.

</details>

## Further reading

- [Go release history](https://go.dev/doc/devel/release)
- [Docker multi-stage builds](https://docs.docker.com/build/building/multi-stage/)
- [GitHub Actions](https://docs.github.com/actions)
- [Kubernetes probes](https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/)
- [Go vulnerability management](https://go.dev/doc/security/vuln/)

- [Official Go documentation](https://go.dev/doc/)
- [Go Proverbs](https://go-proverbs.github.io/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Blog](https://go.dev/blog/)
