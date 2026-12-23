# 17 · HTTP and Node Servers from Scratch

## Overview

HTTP is the contract between a client and a server. Express helps route and compose requests, but it is easier to debug if the learner first sees Node's lower-level server and understands methods, status codes, headers, and connection behavior.

## Learning objectives

- Explain request and response structure, methods, headers, and status codes.
- Distinguish safe and idempotent HTTP methods.
- Explain caching, content negotiation, cookies, CORS, keep-alive, TLS, and protocol versions.
- Build a raw node:http server and compare it with Express 5.
- Use Express route params, query values, JSON parsing, and routers.
- Test an app without binding a port.

## HTTP message and method semantics

HTTP is a request/response protocol carried over a connection. A request has a method, target, headers, and optional body. A response has a status, headers, and optional body. GET is safe by semantics and idempotent. PUT and DELETE are intended to be idempotent but are not safe. POST is generally neither. Idempotency means repeating the same request has the same intended effect, not necessarily the same response bytes.

~~~text
client ──method + target + headers + body──► server
client ◄─status + headers + representation── server
             connection can carry more requests
~~~

### Predict the output 1

~~~ts
const safeMethods = new Set(["GET", "HEAD", "OPTIONS"]);
const retryableStatus = 503;
console.log(safeMethods.has("GET"), safeMethods.has("DELETE"), retryableStatus);
~~~

<details><summary>Answer and reasoning</summary>

true false 503. The Set contains safe method names; DELETE is idempotent by intended semantics but not safe. A 503 signals temporary service unavailability and may be retried under an appropriate policy.

</details>

### Predict the output 2

~~~js
const response = new Response("created", { status: 201, headers: { location: "/v1/payments/pay-1" } });
console.log(response.status, response.headers.get("location"));
~~~

<details><summary>Answer and reasoning</summary>

201 /v1/payments/pay-1. The status identifies creation and Location identifies the created resource.

</details>

### Predict the output 3

~~~js
const headers = new Headers({ "cache-control": "private, max-age=60", etag: "\"v1\"" });
console.log(headers.get("cache-control"), headers.has("etag"));
~~~

<details><summary>Answer and reasoning</summary>

private, max-age=60 true. Cache-Control sets policy and ETag identifies a representation version for conditional requests.

</details>

HTTP status families communicate outcome: 2xx success, 3xx redirection or validation, 4xx client-side request/auth/resource issues, and 5xx server/dependency failures. Use specific status codes and stable error bodies. Cache-Control defines freshness and who may cache. ETag can support If-None-Match and return 304 when a representation is unchanged. Content-Type describes the sent body. Accept describes representations the client can receive.

> **Common misconception** An idempotent request must return identical status and bytes every time. The key guarantee concerns the intended effect of repeating the request.

> **Idiomatic way** Use POST for creation commands and PUT for replacing a known resource representation. Add an idempotency key when a non-idempotent payment request needs safe retries.

> **Interview Question** Which method is safe and idempotent? **Model answer** GET is both. PUT and DELETE are idempotent by intended semantics but are not safe because they can change server state.

> **Interview Question** How do ETag and Cache-Control differ? **Model answer** Cache-Control expresses cache policy. ETag is a validator clients can send back to check whether a representation changed.

> **Interview Question** When does a server use 304? **Model answer** When the client's conditional request validator still matches and the cached representation remains current.

### Task: define a payment HTTP contract

Choose route method, idempotency behavior, status codes, Location, cache policy, and request headers for creating a transfer. Difficulty: Medium. Reference: [HTTP contract task](../../solutions/ch17/tasks/http-contract.md).

## Browsers, connections, and security concepts

Cookies are small browser-managed values sent according to domain, path, secure, and SameSite rules. CORS is a browser policy that controls whether frontend JavaScript may read a cross-origin response. A preflight is an OPTIONS request browsers use before some non-simple cross-origin requests so the server can authorize method and headers. CORS is not authentication and does not stop non-browser clients.

HTTP/1.1 commonly multiplexes requests through persistent connections but has ordering constraints per connection. HTTP/2 multiplexes streams over one connection with binary framing and header compression. TLS authenticates the server (and optionally the client) and encrypts transport so intermediaries cannot casually read or alter bytes. Keep-alive reuses a connection and reduces handshake and setup costs. These are transport concepts; application code still sees HTTP request/response semantics.

> **Warning** CORS does not protect an API from curl, a mobile app, or a malicious server-side client. Enforce authentication and authorization at the API.

### Task: distinguish CORS from access control

Write one browser scenario where a preflight succeeds but the API must still reject an unauthenticated request. Difficulty: Easy. Reference: [content negotiation task](../../solutions/ch17/tasks/content-negotiation.md).

## A raw Node server and Express

Node's http module exposes the request stream and response writer. The server author must route paths, parse bodies, choose status and headers, and propagate errors. Express supplies routing and middleware composition but does not change HTTP's underlying contract.

<!-- source-file: solutions/ch17/examples/raw-http/run.mjs -->
~~~js
import { createServer } from "node:http";

const server = createServer((request, response) => {
  response.writeHead(200, {
    "content-type": "application/json; charset=utf-8",
    "cache-control": "no-store",
  });
  response.end(JSON.stringify({ method: request.method, path: request.url }));
});
server.listen(0, "127.0.0.1");
await new Promise((resolve) => server.once("listening", resolve));
try {
  const address = server.address();
  if (!address || typeof address === "string") throw new Error("Expected TCP address");
  const response = await fetch("http://127.0.0.1:" + address.port + "/health");
  console.log(response.status, await response.text());
} finally {
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
}
~~~

Expected output

~~~text
200 {"method":"GET","path":"/health"}
~~~

Why it works this way: HTTP keeps the wire contract independent from a particular framework. Node exposes a small primitive server API. Express is a library on top of that server which centralizes route matching, middleware, and common parsing.

> **Common misconception** Express 5 is a separate network runtime. Express handles requests on Node's HTTP server and exposes a higher-level API.

> **Interview Question** Why build a raw server before using Express? **Model answer** It shows what parsing and routing work the framework handles and makes the framework's abstractions easier to reason about.

### Mid-chapter task: content negotiation

Return JSON when Accept permits JSON and return 406 for an unsupported representation. Requirements: test both cases. Difficulty: Medium. Reference: [content negotiation task](../../solutions/ch17/tasks/content-negotiation.md).

## Chapter project: HTTP notes API

Build the API in [the full project specification](../../solutions/ch17/project/README.md). The starter idea begins with raw node:http, then moves to an Express 5 app factory and supertest.

## Recap

- HTTP messages carry method, target, headers, status, and optional body.
- Safe methods are read-oriented; idempotent methods tolerate repeats of intended effects.
- Cache-Control defines policy and ETag validates representations.
- Content-Type describes a body and Accept requests a representation.
- CORS is a browser read policy, not server authorization.
- TLS protects the transport and keep-alive reuses connections.
- HTTP/2 multiplexes streams while the application still handles HTTP semantics.
- Express builds on Node's HTTP server and does not replace the protocol.

## Self-check quiz

1. Predict the raw server's response status and JSON for GET /health.
2. Why can DELETE be idempotent but unsafe?
3. What is the purpose of an ETag?
4. What does a CORS preflight authorize?
5. Why is CORS not authentication?

<details><summary>Answers</summary>

1. 200 with {"method":"GET","path":"/health"}.
2. Repeating the intended deletion has the same effect, but the first request changes server state.
3. It validates whether a cached representation is still current.
4. It asks whether a browser may make a particular cross-origin request with specified method/headers.
5. Non-browser clients ignore CORS, and CORS does not prove user identity or permissions.

</details>

## Further reading

- [MDN HTTP overview](https://developer.mozilla.org/en-US/docs/Web/HTTP/Overview), [methods](https://developer.mozilla.org/en-US/docs/Web/HTTP/Methods), and [status codes](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status).
- [RFC 9110 HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110) and [RFC 9111 caching](https://www.rfc-editor.org/rfc/rfc9111). Read sections by topic rather than beginning to end.
- [Node HTTP](https://nodejs.org/api/http.html), [Express 5 docs](https://expressjs.com/en/5x/api.html), and [Supertest](https://github.com/ladjs/supertest).
- [MDN CORS](https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS), [cookies](https://developer.mozilla.org/en-US/docs/Web/HTTP/Cookies), and [TLS](https://developer.mozilla.org/en-US/docs/Web/Security/Transport_Layer_Security).
- [javascript.info: network requests](https://javascript.info/network) and the [ECMAScript specification](https://tc39.es/ecma262/) for JavaScript runtime rules around these APIs.
