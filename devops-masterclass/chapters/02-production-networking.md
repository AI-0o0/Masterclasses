# Chapter 2 — Production, servers, and networking

## Learning objectives and prerequisites

Explain server, process, port, DNS, TLS, reverse proxy, and health check. Prerequisite: Chapters 0–1.

## Problem first

An API that answers on a laptop may be unreachable from outside it. Production means a real user-facing environment with controlled access, availability expectations, backups, monitoring, and operational ownership.

A **server** is a computer or process providing a service. A **port** identifies a network service on a host; the API listens on 8000 and PostgreSQL on 5432. **DNS** maps a name to an address. **TLS** encrypts and authenticates network traffic; HTTPS is HTTP protected by TLS. A **reverse proxy** receives public requests and forwards them to an internal service. A **health check** asks whether a service can serve work.

```mermaid
flowchart LR
  User -->|HTTPS :443| DNS --> Proxy
  Proxy -->|HTTP private :8000| API
  API -->|private :5432| DB[(PostgreSQL)]
```

Use a managed load balancer and TLS termination for public services when operational simplicity and standard HTTPS matter; avoid exposing database ports publicly. Trade-off: managed services reduce server work but add cost and provider dependency. For local learning, use loopback ports only.

### Task 2.1 (10 minutes): inspect listeners
Run `docker compose -f app/compose.yaml config` and identify published ports. Success check: only API port 8000 is published.

<details><summary>Solution</summary>The Compose `ports` mapping exposes host port 8000 to container port 8000. PostgreSQL has no published host port and is reachable only on the Compose network.</details>

## Worked example

```sh
docker compose -f app/compose.yaml up --build
curl -i http://localhost:8000/health
```

Expected HTTP `200` and `{"status":"ok"}` after startup. If the database is unavailable, the API returns `503`; check `docker compose -f app/compose.yaml logs db api`.

### Task 2.2 (15 minutes): map a request
Write the exact path from browser to API to database. Success check: distinguish DNS lookup, TCP port, and HTTP request.

<details><summary>Solution</summary>DNS resolves the hostname; TCP connects to the proxy on 443; TLS protects HTTPS; proxy forwards to API port 8000; API opens a database connection to 5432.</details>

## Common mistakes and debugging

- `localhost` inside a container means that container: use Compose service name `db` for database connections.
- Connection refused: inspect process health and port mapping.
- DNS resolves but request fails: check security rules, listener, TLS, and proxy target separately.

## Project

Run the API locally and produce a request path diagram plus a health-check result.

Verification: health returns 200; database is not publicly published; diagram labels ports and TLS boundary.

## References

[MDN HTTPS](https://developer.mozilla.org/en-US/docs/Glossary/HTTPS), [AWS Route 53 DNS](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html).
