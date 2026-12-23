# 27 · Performance and Debugging Node Services

## Overview

Performance work begins with evidence. A Node service can be slow because JavaScript blocks the event loop, because it waits on an external dependency, because a connection pool is exhausted, or because it allocates too much memory. This chapter builds a small measurement tool and teaches a repeatable path from symptom to profile to safe change.

## Learning objectives

- Measure event-loop delay and utilization with Node's perf_hooks.
- Explain why CPU-heavy JavaScript blocks unrelated requests.
- Move CPU work to worker_threads and account for message and lifecycle costs.
- Capture CPU and heap profiles and read a retaining path.
- Evaluate connection pools, caches, and streams with measurable limits.
- Benchmark a service without mistaking one noisy run for evidence.

## A performance model

The main JavaScript thread runs one callback at a time. A long callback delays timers, promise continuations, socket processing, and requests that are ready to run. The libuv thread pool handles selected native operations, while worker_threads run JavaScript in separate isolates. More threads add scheduling and serialization costs, so workers help CPU parallelism only when the measured work justifies them.

~~~text
request latency = queue wait + event-loop wait + service work + dependency wait

main isolate:       callbacks ── synchronous CPU ── callbacks
libuv pool:         selected native operations
worker_threads:     separate JavaScript isolates; messages cross the boundary
~~~

### Predict the output 1

~~~js
const start = performance.now();
const end = start + 25;
while (performance.now() < end) {}
console.log("blocked at least", Math.round(end - start), "ms");
~~~

<details><summary>Answer and step-by-step reasoning</summary>

Output begins with blocked at least 25 ms. The exact measured elapsed time varies by machine. The loop occupies the main thread until its condition becomes false; no other JavaScript callback runs during that interval.

</details>

### Predict the output 2

~~~js
const samples = [9, 1, 5, 3];
const sorted = [...samples].sort((left, right) => left - right);
console.log(sorted[1], samples.join(","));
~~~

<details><summary>Answer and step-by-step reasoning</summary>

Output: 3 9,1,5,3. The numeric comparator sorts a copy, so selecting the second ordered sample does not mutate the original input.

</details>

### Predict the output 3

~~~js
const order = [];
setImmediate(() => order.push("recorded"));
await new Promise((resolve) => setImmediate(resolve));
console.log(order[0]);
~~~

<details><summary>Answer and step-by-step reasoning</summary>

Output: recorded. Both immediates are queued in registration order for the check phase. This does not imply that a top-level setTimeout(0) always runs before or after setImmediate; that relationship depends on the scheduling context.

</details>

> **Common misconception** A worker thread is automatically faster. It moves CPU work away from the main isolate but adds startup, scheduling, and message-copy costs.

> **Rule of Thumb** Measure the p50 and tail latency, event-loop delay, CPU, memory, and dependency saturation before changing architecture.

> **Interview Question** Why can one CPU-heavy request slow unrelated requests? **Model answer:** Their callbacks share the main JavaScript thread. While a synchronous callback runs, ready callbacks cannot make progress.

## Runnable experiment: percentile and worker thread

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

Expected output:

~~~text
p50 ms 5
p95 ms 13
~~~

Nearest-rank percentile selects a position in sorted samples. This is a simple teaching estimator; production histogram systems have their own bucket and interpolation semantics. The project separately samples event-loop delay with monitorEventLoopDelay and can execute a CPU sum in a worker thread.

## Profiling and memory investigations

Capture a CPU profile with Node's --cpu-prof option and a heap profile with --heap-prof. Open the profile in Chrome DevTools, identify the hot stacks, and check whether work is self time or inherited child time. A flame graph's wide stacks consume more of the captured samples. For memory, take heap snapshots around a repeatable workload and inspect retaining paths: a listener, timer, closure, or unbounded cache can keep an object reachable.

~~~bash
node --cpu-prof dist/main.js
node --heap-prof dist/main.js
~~~

Use --inspect with DevTools for an interactive CPU profile and heap snapshot. Avoid taking snapshots casually in production: snapshot generation can pause the process and needs substantial memory. A tool such as clinic or 0x can automate profiling and flame-graph generation, but it does not replace a controlled workload.

### Mid-chapter task: profile a slow report

Run the project with the CPU profiler, identify the hottest report function, and compare it with a worker-thread implementation. Requirements: record workload size, runtime, environment, profile artifact, and correctness checks. Hint: move only pure CPU work; leave database transactions on the service boundary. Difficulty: Medium. Reference: [profile task](../../solutions/ch27/tasks/profile.md).

## Pools, streams, caching, and load tests

An exhausted PostgreSQL pool can look like a slow query because requests queue before reaching the database. Measure checked-out and waiting clients, transaction duration, and query latency before increasing pool size. Larger pools can increase contention and overload the database. Caches reduce repeated work but need bounded memory, clear invalidation rules, and keys that include tenant and authorization context when data is scoped.

Streams bound memory when each stage respects backpressure. If a producer ignores the writable side's capacity, buffered chunks grow until memory pressure appears. Prefer pipeline and bounded queues to collecting an unlimited result set in memory.

Use autocannon or k6 to produce repeatable traffic. Fix the Node version, machine, dataset, warm-up, request mix, and duration. Report concurrency, throughput, error rate, and latency percentiles. Compare one change at a time and repeat runs; do not use the best run as the result.

### Mid-chapter task: find a retaining path

Create and remove a listener that captures a large object, take snapshots before and after, and explain the retaining path. Requirements: show the owner that retains the closure and a cleanup point. Hint: a reachable emitter keeps its registered listener reachable. Difficulty: Hard. Reference: [leak review](../../solutions/ch27/tasks/leak-review.md).

## Chapter project: performance diagnostics toolkit

Implement percentile selection, event-loop observation, validated CPU work, and a worker-thread runner. The [project specification](../../solutions/ch27/project/README.md) gives the complete file tree, signatures, acceptance commands, and stretch goals. Three deterministic tests cover percentile behavior, invalid inputs, and the worker result. Timing thresholds are intentionally not asserted because host scheduling varies.

## Recap

- Latency includes queueing and dependency wait, not only handler CPU time.
- Long synchronous JavaScript blocks the main event loop.
- Worker threads isolate JavaScript CPU work but add coordination cost.
- Profiles identify where time and retained memory go.
- Connection pools, caches, and streams need explicit bounds.
- Load tests must control the workload and report percentiles and errors.
- A performance claim needs repeatable measurements and correct output.

## Self-check quiz

1. Why does CPU-heavy JavaScript delay unrelated socket callbacks?
2. What does a heap snapshot retaining path show?
3. What should you compare before increasing a database pool?
4. Why is a worker thread not free parallelism?
5. Which metrics should a load-test report include?

<details><summary>Answers</summary>

1. The single main JavaScript thread is occupied until the current synchronous callback returns.
2. The reference chain that keeps an object reachable and prevents collection.
3. Pool waiters, checked-out clients, query latency, transaction duration, and database capacity.
4. It adds worker startup, message transfer, scheduling, and lifecycle costs.
5. Throughput, concurrency, error rate, and latency percentiles under a documented workload.

</details>

## Further reading

- [Node.js perf_hooks](https://nodejs.org/api/perf_hooks.html), [worker_threads](https://nodejs.org/api/worker_threads.html), and [CLI profiling flags](https://nodejs.org/api/cli.html#--cpu-prof)
- [Node.js diagnostics](https://nodejs.org/en/learn/diagnostics) and [V8 profiling](https://v8.dev/docs/profile)
- [Chrome DevTools performance](https://developer.chrome.com/docs/devtools/performance) and [memory](https://developer.chrome.com/docs/devtools/memory-problems)
- [Autocannon](https://github.com/mcollina/autocannon) and [k6](https://grafana.com/docs/k6/latest/)
- [MDN performance](https://developer.mozilla.org/en-US/docs/Web/API/Performance_API), Node streams, and the earlier event-loop chapter
