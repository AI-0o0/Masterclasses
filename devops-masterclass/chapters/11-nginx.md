# Chapter 11 - Web servers and reverse proxies with Nginx

## Objectives and prerequisites

Place Nginx in front of the API, explain TLS termination and proxy headers, and debug upstream errors. Prerequisite: Chapters 0-10. Nginx is a web server and reverse proxy; an upstream is the service it forwards to.

## Problem, analogy, concept, internals

Clients should not know internal ports and services. Analogy: a receptionist accepts visitors, checks the door, and sends them to an office. Nginx accepts a socket, matches a location, forwards HTTP, and returns the upstream response.

```mermaid
flowchart LR
  User -->|HTTPS 443| Nginx
  Nginx -->|HTTP 8000| API
  API --> DB
```

Use Nginx for TLS termination, static files, buffering, and routing; do not make it a replacement for an application load balancer at scale without an operational reason. Trade-off: simple control and low cost versus patching and high availability responsibility.

## Worked example

```nginx
server {
  listen 80;
  server_name _;
  location / {
    proxy_pass http://api:8000;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
  }
}
```

Expected: a request to Nginx reaches the API; this config is a template and was not run here.

### Task 11.1 (10 minutes): route map

Explain `proxy_pass` and each header. Success: you can identify original host, client chain, and scheme.

<details><summary>Solution</summary>`proxy_pass` selects the upstream; `Host` preserves hostname; `X-Forwarded-For` records client proxies; `X-Forwarded-Proto` records HTTP/HTTPS at the edge.</details>

### Task 11.2 (15 minutes): failure classes

Distinguish Nginx 502, 504, and API 503. Success: each has a different next command.

<details><summary>Solution</summary>502 suggests upstream connection/protocol failure; 504 suggests timeout; 503 is the API reporting unavailable dependency. Check Nginx logs, upstream health, and API logs respectively.</details>

### Task 11.3 (10 minutes): config test

Run `nginx -t` on a local Nginx installation. Success: syntax and configuration test pass.

<details><summary>Solution</summary>`nginx -t` validates syntax and referenced files. It does not prove application health.</details>

## Break it and fix it

Change upstream port 8000 to 8001, observe 502, then restore it and verify `/health`.

## Common mistakes, cheat sheet, interview

Use `nginx -t`, inspect access/error logs, and verify DNS/TLS separately. 502 is bad upstream response; 504 is timeout; 503 is service unavailable. Never trust forwarded headers from arbitrary clients without an edge trust policy.

## Project

Run API plus Nginx locally, route `/notes`, add a health route, and record logs for success and upstream failure.

Verification: proxy config passes; API is not the public entrypoint; failure class is diagnosed with evidence.
