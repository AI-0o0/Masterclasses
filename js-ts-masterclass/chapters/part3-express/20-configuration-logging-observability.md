# 20 · Configuration, Logging and Observability

## Overview

Production services need to explain what they are doing without leaking secrets or overwhelming operators. This chapter builds four foundations: configuration validated before the server listens, request IDs preserved across asynchronous work, structured logs, and metrics with bounded labels. It also separates liveness from readiness so deployment systems can make the right decision when a dependency is unhealthy.

## Learning objectives

- Validate environment strings once at startup and fail fast on invalid configuration.
- Explain how AsyncLocalStorage preserves request context across promise continuations.
- Use Pino structured fields and child loggers instead of interpolated strings.
- Expose Prometheus counters and histograms without high-cardinality labels.
- Distinguish liveness from readiness and define dependency checks.
- Explain how logs, metrics, and traces answer different operational questions.

## Configuration is untrusted input

Environment variables arrive as strings, can be missing, and can be malformed. Parse them at the composition root before opening a port or creating pools. Keep parsed values in an immutable config object and pass it to the modules that need it.

~~~ts
const port = Number(process.env.PORT);
if (!Number.isInteger(port) || port < 1 || port > 65_535) {
  throw new Error("PORT must be an integer from 1 to 65535");
}
~~~

This direct check shows the boundary problem. The reference project uses Zod to validate and transform PORT, validate a database URL, and apply safe defaults. Fail-fast behavior is useful because a broken process should not look healthy while silently running with the wrong settings.

> **Common misconception** A TypeScript interface for process.env validates runtime values. It only changes what the compiler allows; environment strings still need parsing.

> **Idiomatic way** Parse config once during startup, then inject typed values instead of reading environment variables throughout the codebase.

### Mid-chapter task: validate startup settings

Add APP_ORIGIN as a URL and reject wildcard origins in production. Include one valid and one invalid test. Difficulty: Easy. Reference: the project configuration.

## Request context and AsyncLocalStorage

An HTTP request crosses asynchronous boundaries: a promise continuation, a database callback, a timer, or a stream event. AsyncLocalStorage associates a store with the current async execution chain. It is backed by Node async-resource tracking; it is not a new event-loop queue and does not make work parallel.

~~~mermaid
sequenceDiagram
  participant M as Request middleware
  participant A as AsyncLocalStorage
  participant H as Handler
  participant P as Promise continuation
  M->>A: run request id
  A->>H: invoke handler in context
  H->>P: await database promise
  P->>A: resume with same async context
~~~

### Predict the output 1

~~~js
const context = { requestId: "req-7" };
console.log(context.requestId);
~~~

<details><summary>Answer</summary>

req-7. This is the value that request context will carry through the async chain.

</details>

### Predict the output 2

~~~js
const context = { requestId: "req-8" };
await Promise.resolve();
console.log(context.requestId);
~~~

<details><summary>Answer</summary>

req-8. Await suspends the current function and resumes it later; a properly established AsyncLocalStorage store is preserved across that continuation.

</details>

### Predict the output 3

~~~js
const ids = ["req-a", "req-b"];
console.log(ids.map((id) => id.toUpperCase()).join(","));
~~~

<details><summary>Answer</summary>

REQ-A,REQ-B. Each request gets its own context value; request IDs should not be stored in one mutable global variable.

</details>

### Runnable experiment

<!-- source-file: solutions/ch20/examples/request-context/run.ts -->
~~~ts
import { AsyncLocalStorage } from "node:async_hooks";

type RequestContext = Readonly<{ requestId: string }>;
const context = new AsyncLocalStorage<RequestContext>();

function currentRequestId(): string {
  const store = context.getStore();
  if (!store) throw new Error("request context missing");
  return store.requestId;
}

async function handlePayment(requestId: string): Promise<void> {
  await context.run({ requestId }, async () => {
    console.log("start " + currentRequestId());
    await Promise.resolve();
    console.log("database " + currentRequestId());
  });
}

await Promise.all([handlePayment("req-a"), handlePayment("req-b")]);
~~~

Expected output:

~~~text
start req-a
start req-b
database req-a
database req-b
~~~

Why it works this way: each call to run establishes a separate store for async resources created in its callback. The microtasks resume with the store that existed when they were scheduled, so IDs do not overwrite each other.

> **Common misconception** AsyncLocalStorage makes a program concurrent or thread-safe. It propagates context; the main JavaScript thread still executes callbacks one at a time.

> **Interview Question** How is AsyncLocalStorage related to the event loop? **Model answer:** Node tracks async resources and restores the associated store when their callbacks run. The event loop schedules callbacks; AsyncLocalStorage supplies their logical context.

## Structured logging with Pino

Structured logs are records with stable fields: timestamp, level, request ID, operation, and safe identifiers. A child logger adds fields once, so every log from that request carries the same request ID. Do not log passwords, bearer tokens, refresh tokens, webhook secrets, or raw payment credentials.

~~~ts
const requestLogger = logger.child({ requestId, tenantId });
requestLogger.info({ route: "POST /v1/transfers" }, "transfer accepted");
~~~

Use log levels to express operational importance. Avoid building large strings before the logger decides whether a level is enabled. Pino supports serializers and redaction; configure redaction centrally and still avoid passing secrets into log calls.

### Mid-chapter task: structured request log

Add a service method that emits one start record and one completion record with a request ID and elapsed milliseconds. Assert that its logger receives objects rather than one interpolated message. Difficulty: Medium. Reference: Pino documentation.

## Metrics and cardinality

Metrics summarize behavior over time. Counters increase; gauges can rise and fall; histograms accumulate observations in buckets. Labels create time series. A route label chosen from a finite route template is bounded; raw URL, account ID, email, exception text, or request ID can create unbounded series and overload the metrics backend.

The example uses method and status labels, both from small finite sets. A histogram of request duration can use route template and status class if both are bounded.

> **Rule of Thumb** A label belongs in a metric only if the set of possible values is small and known before traffic arrives.

## Liveness, readiness, and traces

Liveness answers “is the process alive enough that restarting it may help?” Readiness answers “can this instance safely accept this class of traffic now?” A database-backed write API may require database readiness; an API that can serve cached reads may have different readiness requirements. Do not make liveness depend on every remote service or a temporary outage can cause restart storms.

Metrics show aggregate rates and latency distributions. Logs show discrete events with context. Traces connect spans across service boundaries. OpenTelemetry trace IDs can be copied into log fields so an operator can move from a slow metric to a trace and then to relevant logs.

## Chapter project: observable service foundation

Complete the project specification in solutions/ch20/project/README.md. The reference solution uses local registries and fake dependency checks; it does not connect to a database or telemetry collector.

## Recap

- Environment variables are strings and must be validated at startup.
- AsyncLocalStorage restores request context across tracked async work.
- Pino child loggers attach stable context fields to every event.
- Metrics should use bounded labels; IDs and raw URLs are dangerous labels.
- Liveness and readiness answer different deployment questions.
- Logs, metrics, and traces complement one another.

## Self-check quiz

1. Why parse config once before listening?
2. Does AsyncLocalStorage make a CPU-heavy handler run in parallel?
3. Why is request ID a bad Prometheus label?
4. What should liveness do when PostgreSQL is temporarily unavailable?
5. How do a metric and a trace differ?

<details><summary>Answers</summary>

1. Invalid configuration fails before the process accepts traffic, and downstream code receives typed parsed values.
2. No. It propagates context; CPU-heavy work still blocks the main JavaScript thread unless moved elsewhere.
3. It creates a new time series for each request, causing unbounded cardinality.
4. Usually remain alive if restarting the process will not fix the dependency outage; readiness can fail instead.
5. Metrics aggregate measurements over time; a trace records a path of spans for an individual operation.

</details>

## Further reading

- Node AsyncLocalStorage, Pino, and Prometheus client documentation.
- OpenTelemetry JavaScript and Prometheus instrumentation practices.
- Zod, Express 5, the TypeScript Handbook, and Node.js docs.
- javascript.info and the ECMAScript specification.
