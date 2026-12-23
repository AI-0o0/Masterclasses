# 18 · Express in Depth

## Overview

Express is small enough that the request pipeline remains visible. This chapter turns the raw HTTP ideas from Chapter 17 into a production-shaped service: ordered middleware, one error boundary, runtime validation, idempotency, cache headers, limits, graceful shutdown, and an HTTP client policy. The goal is to understand what Express executes for each request rather than memorizing route snippets.

## Learning objectives

- Trace an Express request through middleware, a handler, and error middleware.
- Explain why Express 5 forwards rejected promises and how that differs from Express 4.
- Validate untrusted request data with Zod and return a stable error contract.
- Design idempotent, paginated, cache-aware REST endpoints.
- Configure request-size limits, CORS, security headers, timeouts, compression, and shutdown deliberately.
- Build an app factory that is easy to test with Supertest.

## The middleware pipeline is a chain of responsibility

Each middleware receives (request, response, next). Calling next() transfers control to the next matching layer. Sending a response ends the normal path. Calling next(error) selects error middleware, whose first parameter is the error and whose four-argument shape is how Express recognizes it.

~~~mermaid
flowchart LR
  A[request] --> B[request id / limits]
  B --> C[router middleware]
  C --> D[handler]
  D --> E[response]
  D -->|next(error) or rejected promise| F[error middleware]
  F --> E
~~~

### Predict the output 1

~~~js
const trace = [];
trace.push("a");
trace.push("b");
console.log(trace.join(","));
~~~

<details><summary>Answer</summary>

a,b. A middleware trace is a sequence of calls until a layer yields with next().

</details>

Step by step: the first push appends a; the second appends b; join reads the array in order.

### Predict the output 2

~~~js
const trace = [];
function first(next) { trace.push("first-before"); next(); trace.push("first-after"); }
function second(next) { trace.push("second"); next(); }
first(() => second(() => undefined));
console.log(trace.join(" -> "));
~~~

<details><summary>Answer</summary>

first-before -> second -> first-after. next() is a nested call, so control returns to the first middleware after the downstream chain completes.

</details>

Step by step: first records before, invokes second, second records and returns, then first resumes and records after.

### Predict the output 3

~~~js
const trace = [];
function route(next) { trace.push("route"); next(new Error("declined")); }
function ordinary(next) { trace.push("ordinary"); next(); }
function error(error) { trace.push("error:" + error.message); }
route((problem) => problem ? error(problem) : ordinary(() => undefined));
console.log(trace.join(" -> "));
~~~

<details><summary>Answer</summary>

route -> error:declined. An error changes the selected chain; ordinary middleware is skipped until error middleware handles or forwards the error.

</details>

Step by step: route calls its continuation with an error. The continuation invokes error, which records the message. There is no call to ordinary.

### Runnable experiment

<!-- source-file: solutions/ch18/examples/middleware/run.ts -->
~~~ts
import express from "express";
import request from "supertest";

const app = express();
app.use((req, _res, next) => {
  console.log("before " + req.path);
  next();
});
app.get("/ok", (_req, res) => {
  console.log("handler");
  res.on("finish", () => console.log("finish 200"));
  res.status(200).send("ok");
});
app.get("/boom", (_req, _res, next) => {
  next(new Error("ledger unavailable"));
});
app.use(
  (
    error: Error,
    _req: express.Request,
    res: express.Response,
    _next: express.NextFunction,
  ) => {
    console.log("error " + error.message);
    res.status(503).json({ error: "dependency_unavailable" });
  },
);

const ok = await request(app).get("/ok");
console.log("ok status", ok.status);
const boom = await request(app).get("/boom");
console.log("boom status", boom.status, boom.body.error);
~~~

Expected output:

~~~text
before /ok
handler
finish 200
ok status 200
before /boom
error ledger unavailable
boom status 503 dependency_unavailable
~~~

Why it works this way: Express walks a stack of layers. The /ok handler calls next() after registering the response finish event, so the response completes and then the request code observes status 200. /boom calls next(error), so the four-argument handler runs.

> **Common misconception** next() means “send the response.” It means “continue dispatch.” A handler must send a response or deliberately delegate.

> **Idiomatic way** Register request context and limits early, routes next, the not-found layer after routes, and one error handler last.

> **Interview Question** Why must error middleware have four parameters? **Model answer:** Express identifies error middleware by the (error, request, response, next) signature, even if next is unused.

> **Interview Question** What happens when middleware sends a response and calls next()? **Model answer:** Downstream code can attempt a second response and trigger ERR_HTTP_HEADERS_SENT; send once and stop the chain.

## Express 5 async handlers and boundary validation

Express 5 observes a returned promise from a route or middleware. If it rejects, Express calls next(rejection). Express 4 required a wrapper such as Promise.resolve(handler()).catch(next). This only handles propagation; it does not validate data or make a database transaction atomic.

Parse at the boundary. request.body, query values, headers, and route parameters are attacker-controlled JavaScript values. Zod converts the unknown value into a checked value or a structured failure.

> **Warning** A TypeScript type on request.body cannot inspect a JSON payload at runtime. It disappears from emitted JavaScript.

### Mid-chapter task: error ordering

Add a route that calls next(new Error("quota")), then prove that normal middleware registered after the route is skipped while four-argument error middleware runs. Requirements: one Supertest assertion and a trace array. Difficulty: Medium. Reference: [error-ordering](../../solutions/ch18/tasks/error-ordering.md).

## REST behavior: idempotency, pagination, and cache metadata

Resource routes should expose stable representations. Use bounded limits, deterministic ordering, and explicit status codes. A payment creation command is usually POST; if clients may retry after a network timeout, require an idempotency key and persist the key, request hash, result, and status in the same database transaction as the business write. A memory Map demonstrates the shape but is not a durable implementation.

Use Cache-Control for freshness policy and ETag for representation validation. A collection ETag must change when the representation changes. Cursor pagination is preferable to unbounded offsets when rows are inserted while a client is paging.

### Mid-chapter task: idempotency replay

Hash a canonical request body. Reusing a key with the same body replays; a different body returns 409 idempotency_key_reused. Difficulty: Hard. Reference: [idempotency-replay](../../solutions/ch18/tasks/idempotency-replay.md).

### Mid-chapter task: conditional cache

Implement If-None-Match for a collection endpoint and return 304 with no JSON body when the ETag matches. Difficulty: Medium. Reference: [conditional-cache](../../solutions/ch18/tasks/conditional-cache.md).

## Production controls and shutdown

Set a JSON body limit and reject oversized requests before business logic. Configure CORS with an explicit origin allowlist; CORS is a browser read policy, not authorization. Add security headers with a reviewed middleware such as Helmet in an application that needs it. Set request and downstream timeouts so a slow client cannot hold resources forever. Compression is useful for large text responses, but it costs CPU and should be measured.

Graceful shutdown is a state transition: stop accepting new connections, allow in-flight work to finish within a deadline, close database pools and message consumers, then exit. server.close() drains new HTTP connections; it does not cancel a handler that never resolves, so pair shutdown with deadlines and cancellation.

## HTTP clients, retries, and documentation

Node's built-in fetch is the client primitive. Wrap it with an AbortController timeout, classify retryable failures, and use exponential backoff with jitter. Retry only operations whose semantics tolerate duplicates, or send an idempotency key. OpenAPI should describe the externally visible contract; generate or validate it from the same schemas where possible.

> **Rule of Thumb** Retry transport failures and selected 5xx responses, not arbitrary 4xx responses. A 429 may be retried after Retry-After; a 400 usually needs a caller fix.

## Chapter project: Express payment service

Implement [the complete project specification](../../solutions/ch18/project/README.md). The reference solution keeps the app factory, errors, tests, and configuration in the matching solutions/ch18/project tree.

## Recap

- Middleware is ordered dispatch; next() continues and next(error) selects the error path.
- Express 5 forwards rejected handler promises to error middleware.
- Runtime schemas are required at JavaScript boundaries.
- Idempotency belongs in durable storage with a request hash and atomic business write.
- Cache-Control expresses policy; ETag validates a representation.
- Limits, timeouts, CORS, headers, and shutdown are explicit service behavior.
- Test an app factory without binding a port.

## Self-check quiz

1. Predict the trace when a route calls next(new Error("x")) and an ordinary middleware follows.
2. Why does Express 5 need no promise wrapper for a rejected async route?
3. Why is an idempotency key insufficient without a request hash?
4. What does 304 Not Modified communicate?
5. What must graceful shutdown do before closing the process?

<details><summary>Answers</summary>

1. The route runs, ordinary middleware is skipped, and error middleware receives the error.
2. Express 5 observes the returned promise and calls next when it rejects.
3. Without a hash, the same key could silently replay a different command.
4. The client validator still matches the current representation, so it may use its cached body.
5. Stop new work, drain or cancel in-flight work by deadline, close resources, and then exit.

</details>

## Further reading

- Express 5 API and Express error handling documentation.
- MDN CORS, HTTP caching, and ETag documentation.
- Zod documentation and Supertest.
- RFC 9110, OpenAPI Specification, and Node fetch documentation.
- javascript.info network requests, the ECMAScript specification, and Node HTTP docs.
