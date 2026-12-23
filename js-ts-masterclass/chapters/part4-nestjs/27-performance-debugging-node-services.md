# 27 · Performance and Debugging Node Services

## Overview

This chapter develops a repeatable way to diagnose slow or unstable Node.js services. You will distinguish time spent waiting in queues from CPU work and dependency latency, read CPU and heap profiles, recognize stream and connection-pool pressure, and apply bounded concurrency and caching carefully. The goal is to make changes from evidence and verify that they preserve behavior.

Production performance is a system property. A fast handler can still serve slow requests if the event loop is blocked, the database pool is saturated, or a remote service is timing out. A cache can reduce latency while returning another tenant’s data if its key is incomplete. A worker thread can protect request responsiveness while making total throughput worse if jobs are tiny and message overhead dominates.

## Learning objectives

After this chapter you can:

- Decompose request latency into queueing, JavaScript, and dependency time.
- Measure event-loop delay and utilization without treating a single sample as a benchmark.
- Capture and interpret CPU profiles, flame graphs, heap profiles, and heap snapshots.
- Diagnose retained objects by following references to their owners.
- Explain stream backpressure and use bounded work queues.
- Decide when worker threads help CPU-bound work and manage their failure lifecycle.
- Tune a PostgreSQL pool from queue and database measurements.
- Design cache keys and invalidation around tenant and consistency boundaries.
- Run controlled load tests and investigate common production incidents.

## 1. Start with a latency model

A request’s wall-clock time is not the same as JavaScript execution time. A useful first decomposition is:

~~~text
observed latency
  = ingress and queue wait
  + event-loop scheduling wait
  + application CPU
  + dependency wait (database, broker, remote HTTP)
  + serialization and response write
~~~

The main JavaScript isolate runs one callback at a time. While synchronous JavaScript is running, another request callback cannot run on that isolate. Node uses operating-system facilities for network I/O and a libuv thread pool for selected operations such as some filesystem, crypto, and DNS work. `worker_threads` create additional JavaScript isolates for CPU work. These are distinct mechanisms.

~~~mermaid
flowchart LR
  C[Client] --> Q[Ingress and request queue]
  Q --> E[Main JavaScript event loop]
  E -->|CPU callback| E
  E -->|database/network wait| D[(Dependency)]
  E -->|CPU job message| W[Worker thread]
  W -->|result message| E
  E --> R[Response]
~~~

A high p99 with a normal median can indicate queueing, occasional slow dependencies, garbage collection, or a small number of expensive inputs. A high event-loop delay suggests the main isolate is not getting scheduled promptly; it does not by itself identify why. Correlate it with CPU, request spans, pool metrics, and workload shape.

### Predict the output 1

~~~js
const start = performance.now();
const deadline = start + 20;
while (performance.now() < deadline) {}
console.log("callback finished");
~~~

<details><summary>Answer and step-by-step explanation</summary>

~~~text
callback finished
~~~

The exact time is machine-dependent, but the text appears only after the synchronous loop finishes. During that loop, the current callback owns the JavaScript stack. A timer or socket callback may become ready, but it cannot run on this isolate until the stack is available.

</details>

### Predict the output 2

~~~js
const samples = [12, 2, 7, 4];
const sorted = [...samples].sort((a, b) => a - b);
console.log(sorted[1], samples.join(","));
~~~

<details><summary>Answer and step-by-step explanation</summary>

~~~text
4 12,2,7,4
~~~

The spread creates a shallow copy. The numeric comparator orders that copy as `[2, 4, 7, 12]`; the original array remains unchanged. Without the comparator, `sort()` compares string representations and would put `12` before `2`.

</details>

### Predict the output 3

~~~js
const order = [];
setImmediate(() => order.push("first immediate"));
await new Promise((resolve) => setImmediate(resolve));
console.log(order[0]);
~~~

<details><summary>Answer and step-by-step explanation</summary>

~~~text
first immediate
~~~

Both callbacks are registered for the check phase in order. The first callback appends its value before the second resolves the promise. This only reasons about two `setImmediate` callbacks; the relative ordering of a top-level `setTimeout(..., 0)` and `setImmediate` is not a portable timing guarantee.

</details>

> **Common misconception** A latency percentile tells you which component is slow. It describes the distribution, not the cause. Use traces and resource metrics to locate the wait.

> **Rule of Thumb** Before optimizing, write down the symptom, workload, baseline, and a falsifiable cause. Change one important variable at a time.

### Mid-chapter task: classify a latency report

A report endpoint has p50 35 ms and p99 1.8 s. CPU is low on average, event-loop p99 delay rises during bursts, and database pool waiters grow. List at least three hypotheses and name the next measurement that would distinguish each. Include what evidence would disprove your leading hypothesis. **Difficulty: Easy.** Reference: [profile task](../../solutions/ch27/tasks/profile.md).

## 2. Event-loop lag, utilization, and CPU profiles

`monitorEventLoopDelay()` samples how late a timer callback runs relative to its expected schedule. Its histogram reports nanoseconds, so convert to milliseconds for human-facing metrics. `performance.eventLoopUtilization()` estimates the share of time the event loop was active during an interval. Neither metric says that JavaScript is the only cause: CPU contention, long native callbacks, and host scheduling can affect observations.

The following helper uses a sorted copy and nearest-rank selection. It rejects non-finite samples because `NaN` makes ordering and percentile results misleading.

<!-- source-file: solutions/ch27/examples/percentile/run.ts -->

~~~ts
export function nearestRank(
  values: readonly number[],
  percentile: number,
): number {
  if (values.length === 0)
    throw new RangeError("at least one sample is required");
  if (percentile <= 0 || percentile > 1)
    throw new RangeError("percentile must be in (0, 1]");
  const sorted = [...values].sort((left, right) => left - right);
  const index = Math.ceil(percentile * sorted.length) - 1;
  const value = sorted[index];
  if (value === undefined) throw new Error("percentile index missing");
  return value;
}

const delays = [8, 2, 5, 1, 13];
console.log("p50 ms", nearestRank(delays, 0.5));
console.log("p95 ms", nearestRank(delays, 0.95));
~~~

Expected output (stored in `solutions/ch27/examples/percentile/expected-output.txt`):

~~~text
p50 ms 5
p95 ms 13
~~~

Nearest-rank selection uses `ceil(p × n) − 1` as a zero-based index. This is one explicit convention; different histogram libraries can interpolate or estimate from buckets, so compare like with like. Production metrics should generally use a maintained histogram implementation rather than retaining every observation in an unbounded array.

### Why profiles work

A CPU profile samples active stacks over time. A flame graph groups stacks: wide regions account for more samples. “Self time” is time attributed to a function’s own work; “total time” includes its callees. A hot function is a candidate for investigation, not automatically a function to rewrite. First check whether the profile contains representative traffic and whether instrumentation or startup distorted it.

~~~bash
node --cpu-prof dist/main.js
node --heap-prof dist/main.js
node --inspect dist/main.js
~~~

For an interactive profile, start with `--inspect`, connect Chrome DevTools to the local process, reproduce a controlled workload, and record a profile. `--cpu-prof` writes a V8 CPU profile on process exit; `--heap-prof` samples allocations. Exact filenames and profile contents depend on the runtime and run. Tools such as `0x` and Clinic can produce flame graphs and diagnostic reports, but they still require a controlled workload and careful interpretation.

A useful workflow is:

1. Reproduce the problem with a bounded, documented workload.
2. Capture a baseline profile and resource measurements.
3. Find a hot stack or repeated expensive allocation.
4. Form a specific explanation, such as repeated parsing inside a loop.
5. Make one change and check output correctness.
6. Repeat the same workload several times and compare distributions, errors, and resource use.

> **Warning** Profiles can contain paths, input fragments, or other sensitive operational details. Treat artifacts as production data and store them with appropriate access controls.

### Runnable experiment: inspect a deterministic percentile

The snippet above is a runnable experiment: it demonstrates that the input is not mutated and that percentile selection is independent of input order. Run it with the repository’s example checker. Its output is deterministic because no clock or scheduler timing is part of the result.

### Mid-chapter task: profile a slow report

Run the project’s CPU-intensive report in a fresh process with `--cpu-prof`. Record Node version, input size, warm-up, run count, profile filename, and the hottest self-time stack. Propose one change and verify result equality before comparing runs. Do not claim a speedup from one run. **Difficulty: Medium.** Reference: [profile task](../../solutions/ch27/tasks/profile.md).

## 3. Heap snapshots, retention, and memory growth

JavaScript garbage collection can reclaim an object only when it is unreachable from the runtime’s roots. A heap snapshot helps answer “what still points to this object?” The retaining path often reveals a long-lived owner: a global map, an event emitter, a timer, a request context captured by a closure, or an unbounded cache.

~~~text
runtime roots
  └── long-lived service
       └── listeners Map
            └── callback closure
                 └── request payload (large object)
~~~

A rising heap after each request does not automatically prove a leak. The garbage collector may not have run, caches may be warming, or buffers may be allocated outside the JavaScript heap. Compare snapshots after a repeatable workload and allow the process to reach comparable collection points. Inspect both JavaScript heap and process RSS; native allocations and buffers can increase RSS without appearing as ordinary objects in the heap view.

### Heap investigation procedure

1. Establish a baseline snapshot after warm-up.
2. Run a fixed number and shape of requests.
3. Allow cleanup and collection to settle; avoid comparing snapshots at unrelated lifecycle points.
4. Capture a second snapshot and compare retained object counts and sizes.
5. Select a growing object and inspect its retaining path.
6. Identify the owner and cleanup boundary, then reproduce after the fix.

Heap snapshot generation can pause the process and requires substantial memory. Do not take one casually on a production process. Use a replica, staging reproduction, or a controlled diagnostic procedure.

> **Common misconception** `WeakMap` is a general cache that automatically solves memory growth. It only avoids keeping object keys alive by itself; it does not bound entries whose keys remain reachable, and it does not offer enumeration for eviction policy.

### Mid-chapter task: find a retaining path

Use the leak-review project task to register a callback that closes over a large request object. Capture snapshots before and after repeated registration, identify the retaining owner, then remove the listener and demonstrate that the owner no longer retains it. Explain why deleting an unrelated local variable is insufficient while the callback remains registered. **Difficulty: Hard.** Reference: [leak review](../../solutions/ch27/tasks/leak-review.md).

## 4. Streams, backpressure, and bounded work

A stream processes chunks incrementally. Backpressure is the signal that a downstream writable cannot accept more data yet. In Node writable streams, `write(chunk)` returning `false` means the producer should wait for `drain` before writing more. `pipeline()` coordinates errors and completion across a pipeline and is usually safer than manually wiring data/end/error listeners.

~~~text
fast source ──chunks──> transform ──chunks──> slow destination
      ^                                      │
      └──────── pause / resume signal ───────┘
~~~

If a producer ignores backpressure, queued buffers can grow with input volume. The same principle applies outside streams: `Promise.all()` over millions of records eagerly creates millions of promises and requests. Use a fixed number of workers, a bounded queue, or a streaming iterator so the amount of in-flight work has a known ceiling.

~~~js
import { once } from "node:events";

async function writeRespectingBackpressure(writable, chunk) {
  if (!writable.write(chunk)) await once(writable, "drain");
}
~~~

This example is a fragment because `writable` must be a configured Node writable and the caller owns ending it and handling errors. For application code, prefer `pipeline(readable, transform, writable)` and test error propagation as well as successful completion.

> **Rule of Thumb** Every queue needs an answer to “how large can it get?” If the answer is “as large as the input,” memory usage is not bounded.

## 5. Worker threads: when CPU work should leave the event loop

Worker threads run JavaScript in separate isolates. They are useful for substantial CPU-bound tasks that can be partitioned, such as image processing or large pure calculations. They are usually a poor fit for tiny work because worker startup, scheduling, serialization, and result handling have costs. They do not make a slow database query faster, and they do not replace asynchronous network I/O.

A safe worker boundary validates both input and output. The project’s `sumInWorker()` creates a worker, sends a safe integer, rejects worker errors and abnormal exits, and checks that the returned message is a number. A production worker pool must additionally bound its size and queue, handle cancellation semantics, shut down cleanly, and define what happens to queued jobs after a worker crash.

~~~text
main isolate                         worker isolate
validate input ── workerData/message ── validate and compute
receive result <── structured clone ─── postMessage(result)
~~~

### Predict the output: message boundary

~~~js
const input = { amount: 12n };
const copy = structuredClone(input);
console.log(copy.amount === input.amount, copy === input);
~~~

<details><summary>Answer and step-by-step explanation</summary>

~~~text
true false
~~~

Structured cloning copies the object graph across the boundary while preserving the `bigint` value. The outer object is a new object, so identity comparison is false. Copying has a cost, and not every JavaScript value is cloneable; worker messages should use a deliberately small data contract.

</details>

### Mid-chapter task: choose a worker boundary

For a report endpoint, separate SQL retrieval, aggregation, and response serialization. Mark which steps are I/O-bound and which are CPU-bound. Move only the pure CPU phase behind a worker interface, define a maximum input size, and compare total latency and event-loop delay under the same workload. **Difficulty: Medium.** Reference: [profile task](../../solutions/ch27/tasks/profile.md).

## 6. Connection pools and dependency saturation

A connection pool limits simultaneous database connections. If all clients are checked out, new requests wait in the pool queue. That queue time is part of request latency even before SQL reaches PostgreSQL. Increasing `max` may reduce application-side waiting while increasing database contention, memory use, and total connections across replicas.

Measure together:

- Pool total, idle, and waiting clients.
- Time to acquire a client separately from query duration.
- Query duration and transaction duration.
- PostgreSQL connection capacity and query contention.
- Number of service replicas and maximum pool size per replica.

For example, if eight replicas each allow 20 connections, the application may attempt up to 160 connections before migrations, workers, and operators are counted. Pool tuning must account for the whole deployment. Keep transactions short: do not hold row locks while making remote HTTP calls, waiting on a broker, or performing expensive CPU work. A transaction’s `await` can be correct, but every awaited operation extends the period in which a connection is checked out and locks may be held.

> **Common mistake** Raising the pool limit because requests wait. First establish whether acquisition wait is the bottleneck and whether PostgreSQL can use the added concurrency.

## 7. Caching without correctness bugs

Caching trades computation and dependency work for stored values and invalidation complexity. A cache key must distinguish every input that can change the authorized representation: tenant, resource identity, filters, pagination cursor, locale, and relevant version or permission context. Do not trust a client-supplied tenant identifier as the authorization scope; derive scope from authenticated context.

A cache policy should specify:

- What is cached and for how long.
- Maximum size or eviction policy.
- Key construction and tenant separation.
- Invalidation or acceptable staleness after writes.
- Behavior on cache outage and stampedes.
- Whether a stale value is safe for this data.

Balances and financial transfer state often need strong freshness. Caching immutable reference data is simpler than caching mutable account balances. A cache outage should not silently authorize an operation using stale state. For expensive identical misses, use request coalescing or a bounded single-flight mechanism; do not let every caller launch duplicate work.

## 8. Load testing and benchmark methodology

Tools such as `autocannon` and k6 generate controlled traffic. A meaningful comparison fixes the runtime version, machine, dataset, request mix, connection behavior, duration, and warm-up. Record concurrency, throughput, error rate, and p50/p95/p99 latency. Repeat runs and report variation. Do not select only the best run.

A load test can overload the test machine or its dependencies. Begin below expected capacity, watch resource saturation, and avoid running destructive workloads against shared systems. Include realistic response sizes and authentication/validation work. A benchmark that bypasses the application’s actual bottleneck answers a different question.

~~~bash
npx autocannon -c 20 -d 30 http://127.0.0.1:3000/reports
~~~

The command is an example invocation, not a recorded result. Run it against a local test service and capture the tool’s output with the environment and service state. Do not store machine-specific latency as an expected-output fixture.

### Mid-chapter task: make a comparison reproducible

Write a short benchmark protocol for the project endpoint: define warm-up, dataset, concurrency, duration, repetitions, metrics, error threshold, and machine/runtime details. Run baseline and one changed version. Report all runs and explain whether the observed difference exceeds run-to-run noise. **Difficulty: Easy.** Reference: [profile task](../../solutions/ch27/tasks/profile.md).

## 9. Production incident walkthroughs

### Blocked event loop

**Symptoms:** unrelated endpoints slow together, event-loop delay rises, CPU is high on one process, and dependency latency may look normal. **Investigation:** correlate lag and CPU with request traces; capture a CPU profile; inspect large synchronous loops, pathological regular expressions, JSON serialization of huge payloads, and synchronous crypto/filesystem calls. **Response:** bound input and work size, use asynchronous APIs, optimize the hot path, or move substantial pure CPU work to a worker pool. Verify tail latency and correctness.

### Unbounded memory

**Symptoms:** RSS or heap grows with request count, garbage collection becomes frequent, and eventually the process is killed or pauses. **Investigation:** compare heap snapshots and process memory; inspect listeners, timers, maps, caches, and closures; determine whether growth is heap, external buffer, or native memory. **Response:** establish a lifecycle cleanup, bound the cache/queue, and prove retained size stabilizes under repeated workload.

### Unhandled rejection and process failure

A rejection that is not observed is a correctness bug. Depending on Node version and process configuration, it may be surfaced as an uncaught exception and terminate the process. Handle errors at the operation boundary, propagate failures through returned promises, and install process-level handlers only for final logging and controlled shutdown. A process-level listener is not a substitute for handling a failed job or request.

### Connection exhaustion

**Symptoms:** pool waiters and acquisition time grow, while query time may remain low; PostgreSQL reports too many connections or resource contention. **Investigation:** count connections across replicas and workers, measure acquisition separately from query execution, and find leaked clients or long transactions. **Response:** release clients in `finally`, shorten transactions, cap per-instance pools, and use a database-side connection proxy if appropriate to the deployment. Increase capacity only after checking database headroom.

> **Interview Question** How can a service have low average CPU and still have a high p99? **Model answer:** Averages hide bursts and queueing. A small number of long callbacks, dependency stalls, pool waits, garbage-collection pauses, or resource contention can affect a tail of requests while most requests remain fast.

## Chapter project: performance diagnostics toolkit

Complete the [Chapter 27 project specification](../../solutions/ch27/project/README.md). It implements nearest-rank percentiles, event-loop observation, safe CPU work, a worker-thread boundary, and deterministic tests. The project’s worker result is correct and repeatable; elapsed-time comparisons are exercises, not unit-test thresholds. Profile artifacts are generated only when you run the profiling commands.

## Recap

- Request latency includes queueing and dependency wait, not only JavaScript execution.
- Event-loop delay is a symptom metric; correlate it with CPU, traces, and resource saturation.
- CPU profiles show sampled active stacks; heap snapshots show retaining paths.
- A reachable listener, timer, closure, or cache can retain large objects.
- Streams and concurrency limits prevent producers from overwhelming consumers.
- Worker threads suit substantial CPU work and add startup and message costs.
- Pool limits must fit the whole deployment and database capacity.
- Cache keys encode authorization and representation inputs; freshness is a correctness rule.
- Load tests need controlled conditions, repeated runs, percentiles, throughput, and errors.
- Production fixes should address a measured cause and preserve output behavior.

## Self-check quiz

1. Why can event-loop delay rise while application CPU appears modest?
2. What is the difference between CPU profile self time and total time?
3. A heap snapshot shows a large payload retained by a listener on a singleton service. What cleanup boundary should you inspect?
4. Why can increasing a database pool make latency worse?
5. What measurements and controls make a before/after load test credible?

<details><summary>Answers</summary>

1. Host scheduling, native callbacks, bursts, and contention can delay timer execution; CPU averages can hide short peaks. Correlate with profiles and traces.
2. Self time belongs to the function’s own sampled work; total time includes work in descendants it called.
3. Inspect when the listener is registered and when the request/job ends; remove the listener or avoid retaining request-scoped state in the singleton.
4. It may increase database contention and total connections across replicas, shifting the queue to PostgreSQL and reducing throughput.
5. Fix runtime, hardware, dataset, request mix, warm-up, duration, concurrency, and repetitions; report throughput, errors, and latency percentiles for every run.

</details>

## Further reading

- [Node.js diagnostics guide](https://nodejs.org/en/learn/diagnostics), [perf_hooks](https://nodejs.org/api/perf_hooks.html), [worker_threads](https://nodejs.org/api/worker_threads.html), and [CLI profiling options](https://nodejs.org/api/cli.html#command-line-options)
- [Node.js streams](https://nodejs.org/api/stream.html), especially backpressure and `pipeline()`
- [Chrome DevTools performance profiling](https://developer.chrome.com/docs/devtools/performance) and [memory problems](https://developer.chrome.com/docs/devtools/memory-problems)
- [V8 profiling](https://v8.dev/docs/profile), [0x](https://github.com/davidmarkclements/0x), and [Clinic.js](https://clinicjs.org/)
- [Autocannon](https://github.com/mcollina/autocannon) and [k6 documentation](https://grafana.com/docs/k6/latest/)
- [node-postgres pool sizing](https://node-postgres.com/features/pooling) and PostgreSQL connection configuration
- Revisit [Chapter 08: Event Loop](../part1-javascript/08-event-loop-and-async-javascript.md), [Chapter 10: Node Essentials](../part1-javascript/10-nodejs-essentials.md), and [Chapter 20: Observability](../part3-express/20-configuration-logging-observability.md)
