# Chapter 6 - Networking: IP, ports, DNS, HTTP, TLS, firewalls, load balancers

## Objectives and prerequisites

Explain IP addresses, ports, DNS, HTTP, TLS, firewalls, and load balancers; diagnose a request hop by hop. Prerequisite: Chapters 1-5. An IP identifies a network interface; a port identifies a service endpoint; DNS maps names to IP addresses.

## The problem and concept

“The API is down” is too vague. Analogy: a city address, building entrance, receptionist, and room are separate routing decisions. DNS finds the building; TCP reaches a port; TLS authenticates/encrypts; HTTP selects a resource; a load balancer distributes requests.

```mermaid
flowchart LR
  Client --> DNS --> IP[IP address]
  IP --> FW[firewall rules]
  FW --> LB[load balancer :443]
  LB --> API[API :8000]
  API --> DB[(database :5432)]
```

```bash
getent hosts example.com
curl -I https://example.com/
curl -v --max-time 5 https://example.com/ 2>&1 | head -30
```

Expected: an IP, HTTP headers, and verbose connection stages. `-I` uses HEAD; `-v` shows diagnostics; `--max-time` bounds duration.

### Pattern: reverse proxy and load balancer

Use a reverse proxy to terminate TLS and route internal services; use a load balancer for multiple healthy instances. Do not expose databases publicly. Trade-off: central policy and availability versus cost and another failure component.

### Task 6.1 (10 minutes): ports

Explain why `localhost:8000` differs from `localhost:5432`. Success: API and PostgreSQL are identified.

<details><summary>Solution</summary>They are separate ports conventionally used by API and database. A port is an endpoint, not the process itself.</details>

### Task 6.2 (15 minutes): DNS evidence

Resolve a real hostname and compare it with `curl -v`. Success: name and connection target are connected.

<details><summary>Solution</summary>`getent hosts` resolves through configured name services; verbose curl shows the address used. Addresses can change.</details>

### Task 6.3 (15 minutes): firewall rule

Write rules for public HTTPS, private API traffic, and database traffic. Success: source and destination are explicit.

<details><summary>Solution</summary>Allow Internet to load balancer 443; load balancer to API 8000; API to database 5432; deny unrelated ingress.</details>

## Break it and fix it

Use `curl http://127.0.0.1:9` to observe connection failure. Check listeners with `ss -lnt`; target a running service rather than opening arbitrary ports.

## Common mistakes, cheat sheet, interview

Do not confuse DNS, routing, TLS, and HTTP failures. `ss -lnt` listeners; `getent hosts` DNS; `curl -v` diagnostics; 443 HTTPS; 80 HTTP; 5432 PostgreSQL. TLS encrypts and authenticates. Load balancers route only to healthy targets.

## Project

Produce a network diagram and troubleshooting tree for DNS failure, timeout, refusal, TLS error, HTTP 404, and HTTP 503.

Verification: each symptom has a command and next decision; database has no public path; diagram labels ports.
