# Chapter 1 - How computers, operating systems, and the web work

## Objectives and prerequisites

By the end, you can describe CPU, memory, storage, process, operating system, client, server, URL, and HTTP. Prerequisite: Chapter 0 and a browser. A computer executes instructions; a CPU performs instruction steps; memory holds active data; storage keeps data after shutdown. An operating system manages hardware and gives programs common services.

## The problem

Typing a URL looks simple, but a request crosses several programs and networks. Without a model, a failure feels random. Analogy: a restaurant order passes from customer to waiter to kitchen to pantry; each handoff has its own failure mode.

## Concept and internals

A client asks for work. A server receives requests and returns responses. A URL identifies a resource. HTTP is a request/response protocol; a method such as `GET` says what operation is requested, a status code reports the result, and a body carries data. The operating system starts a process, gives it memory, schedules CPU time, and connects its file descriptors to a network socket.

```mermaid
sequenceDiagram
  participant B as Browser
  participant D as DNS
  participant S as Server process
  participant DB as Database
  B->>D: resolve example.test
  D-->>B: IP address
  B->>S: HTTP GET /notes
  S->>DB: query rows
  DB-->>S: rows
  S-->>B: HTTP 200 JSON
```

### Pattern: client/server

Use it when a shared service must serve many clients. Do not use a remote server for a tiny calculation that can safely run locally. Trade-off: central updates and data versus network latency and an availability dependency.

## Worked example

```bash
curl -i https://example.com/
```

`curl` is a command-line HTTP client; `-i` prints response headers. Expected output begins with a status such as `HTTP/2 200` and contains a body. Exact output varies.

### Task 1.1 (10 minutes): classify components

Classify browser, API, PostgreSQL, RAM, and SSD as client, server, data service, memory, or storage. Success: each has one reason.

<details><summary>Solution</summary>Browser is a client; API is a server process; PostgreSQL is a database server; RAM is active memory; SSD is persistent storage.</details>

### Task 1.2 (15 minutes): inspect a response

Run `curl -i https://example.com/` and identify status, headers, and body. Success: you can point to all three.

<details><summary>Solution</summary>The first line contains status; lines such as `content-type` are headers; content after the blank line is the body.</details>

### Task 1.3 (10 minutes): draw a failure

Add a DNS failure and a database failure to the diagram. Success: they appear at different hops.

<details><summary>Solution</summary>DNS failure occurs before the server request; database failure occurs after the API receives the request and may produce HTTP 503.</details>

## Break it and fix it

Use `curl https://invalid.example.test` and observe name-resolution failure. Fix it by using a real hostname. Do not disable TLS checks.

## Common mistakes

- Treating a URL as an IP address.
- Calling RAM permanent storage.
- Assuming HTTP 200 proves a database write succeeded.

## Cheat sheet

CPU executes; RAM is active memory; storage persists; process is a running program; client asks; server serves; HTTP transports requests and responses.

## Interview questions with answers

**What is a process?** A running program with operating-system resources. **What happens after entering a URL?** The client resolves the name, establishes transport/security, sends HTTP, and renders the response. **Why can a server be healthy while a request fails?** A dependency, route, permission, or network hop may fail.

## Project

Write a request walkthrough for the Notes API from browser to database, including one failure at each hop.

Verification: diagram has six labeled stages; `curl -i` output is attached; every new term is defined in your notes.
