# 09 · Promises, async/await, and Concurrency Patterns

## Overview

Promises represent an eventual outcome and compose asynchronous work without nesting every callback. They do not make operations parallel by themselves. Backend code still needs explicit choices about sequential work, parallel work, concurrency limits, cancellation, retries, and failure handling.

## Learning objectives

- Explain pending, fulfilled, and rejected promise states and promise adoption.
- Trace fulfillment and rejection through then, catch, and finally.
- Choose among all, allSettled, race, and any based on failure semantics.
- Explain async/await as promise composition and identify forgotten-await bugs.
- Bound concurrency, propagate cancellation, and implement bounded retries.
- Consume async iterables and manage EventEmitter listeners.

## Promise state and resolution

A promise begins pending and settles once to fulfilled with a value or rejected with a reason. Resolving with another promise or thenable adopts that object's eventual state. A then callback returns a new promise in the chain. A thrown exception rejects that next promise. A returned promise is adopted rather than nested as a promise of a promise. This is the essential part of the Promises/A+ resolution procedure.

The useful mental model is a one-way handoff. The executor starts synchronously, but reactions are queued jobs. Resolution first inspects the value: ordinary values fulfill immediately; promises and thenables are adopted; a thrown callback rejects the next promise. The first settlement wins, so a later `reject` cannot undo an earlier `resolve`.

```text
pending ──resolve(value)──► fulfilled
   │                        ▲
   └──reject(reason)──► rejected
 resolve(promise/thenable) adopts its eventual state
 then(onFulfilled, onRejected) returns a new chained promise
```

### Predict the output 1

<!-- source-file: solutions/ch09/examples/promise-1/run.js -->

```js
const promise = new Promise((resolve) => {
  console.log("executor");
  resolve("saved");
});
promise.then((value) => console.log("reaction", value));
console.log("caller");
```

<details><summary>Answer and reasoning</summary>

executor, caller, reaction saved. The Promise executor runs synchronously during construction. A then handler is a promise job and runs after the current stack.
</details>

### Predict the output 2

<!-- source-file: solutions/ch09/examples/promise-2/run.js -->

```js
Promise.resolve("account")
  .then(() => {
    throw new Error("ledger read failed");
  })
  .catch((error) => {
    console.log("recovered", error.message);
    return "fallback";
  })
  .then((value) => console.log(value));
```

<details><summary>Answer and reasoning</summary>

recovered ledger read failed, then fallback. Throw rejects the promise returned by the first then. Catch handles that rejection and returns a value, so the following then sees fulfillment.
</details>

### Predict the output 3

<!-- source-file: solutions/ch09/examples/promise-3/run.js -->

```js
const tasks = [
  Promise.resolve("account"),
  Promise.reject(new Error("offline")),
];
const results = await Promise.allSettled(tasks);
console.log(results.map((result) => result.status).join(","));
```

<details><summary>Answer and reasoning</summary>

fulfilled,rejected. allSettled waits for every input and preserves input order. Each result is an object with status and either value or reason.
</details>

<!-- source-file: solutions/ch09/examples/promise-1/run.js -->

```js
const promise = new Promise((resolve) => {
  console.log("executor");
  resolve("saved");
});
promise.then((value) => console.log("reaction", value));
console.log("caller");
```

Expected output

```text
executor
caller
reaction saved
```

Why it works this way: the executor is intentionally synchronous so the promise can start work immediately. Reactions are always asynchronous jobs, which prevents a handler from running inline just because a promise is already settled. The specification's thenable adoption algorithm prevents nested promise shapes and guards against multiple settlement.

> **Common misconception** A promise is a background thread. It is a result container. The underlying operation may use I/O, a worker pool, or no concurrency at all.

> **Idiomatic way** Return the promise from each chain callback. A missing return silently detaches work from the chain.

> **Interview Question** What happens when a then callback throws? **Model answer** The promise returned by that then call rejects with the thrown value, and a later catch may handle it.

> **Interview Question** Why does promise resolution inspect thenables? **Model answer** It lets different promise implementations compose through a shared then method protocol and adopts the thenable's eventual outcome.

> **Interview Question** What is the difference between resolving and fulfilling a promise? **Model answer** Resolving starts the settlement procedure. If the resolution value is another promise or thenable, the promise remains pending while it adopts that value. It is fulfilled only when the adopted outcome fulfills.

### Task: trace a rejection chain

Add a catch after a rejecting operation, then return a fallback and observe the next then. Requirements: assert both the reason seen by catch and the value seen after recovery. Hint: the callback's return determines the next promise state. Difficulty: Easy. Reference: [promise chain task](../../solutions/ch09/tasks/chains.md).

## Promise combinators and async/await

Promise.all fulfills when all inputs fulfill and rejects on the first observed rejection. It does not cancel remaining work. allSettled waits for every input. race settles with the first outcome of any kind. any fulfills with the first fulfillment and rejects with AggregateError only when every input rejects. The array order for all and allSettled follows input order rather than completion order.

Async functions return promises. Await suspends only the current async function continuation and lets the event loop run other work. Awaiting a non-promise still resumes asynchronously. A try block catches a rejected promise only if it is awaited there. Using forEach with an async callback does not wait for the callback promises because forEach ignores callback return values.

```text
Promise.all     all fulfill ─► ordered values; first rejection rejects aggregate
Promise.allSettled              waits for every result
Promise.race                     first settlement, fulfillment or rejection
Promise.any                      first fulfillment; all fail ─► AggregateError
```

The runnable [combinator experiment](../../solutions/ch09/examples/combinators/run.js) makes the failure policies visible. `all` is for all-or-nothing reads, `allSettled` is for a dashboard that reports partial failure, `race` is for first outcome, and `any` is for the first usable replica.

### Predict the output 1

<!-- source-file: solutions/ch09/examples/await-1/run.js -->

```js
async function load() {
  console.log("load start");
  await 0;
  console.log("load resumed");
}
load();
console.log("caller continues");
```

<details><summary>Answer and reasoning</summary>

load start, caller continues, load resumed. The function runs until await, then its continuation becomes a promise job.
</details>

### Predict the output 2

<!-- source-file: solutions/ch09/examples/await-2/run.js -->

```js
const values = await Promise.all([
  new Promise((resolve) => setTimeout(() => resolve("slow"), 5)),
  Promise.resolve("fast"),
]);
console.log(values.join(","));
```

<details><summary>Answer and reasoning</summary>

slow,fast. Promise.all preserves the input positions even though the second item fulfills first.
</details>

### Predict the output 3

<!-- source-file: solutions/ch09/examples/forEach-async/run.js -->

```js
const rows = ["first", "second"];
rows.forEach(async (row) => {
  await Promise.resolve();
  console.log(row);
});
console.log("caller done");
```

<details><summary>Answer and reasoning</summary>

caller done, first, second. forEach calls both async callbacks, but it does not await their promises. Each callback suspends, so the synchronous caller logs before the reactions resume. Use for...of for sequential work or Promise.all(rows.map(...)) for bounded-by-input parallel work.
</details>

<!-- source-file: solutions/ch09/examples/await-1/run.js -->

```js
async function load() {
  console.log("load start");
  await 0;
  console.log("load resumed");
}
load();
console.log("caller continues");
```

Expected output

```text
load start
caller continues
load resumed
```

> **Common misconception** Promise.all cancels other requests when one rejects. It rejects its own aggregate promise but leaves the inputs running. Use AbortController when the underlying API supports cancellation.

> **Rule of Thumb** Make concurrency visible. Await independent work together, but use a concurrency limiter when the input can be large.

> **Interview Question** How do all and allSettled differ? **Model answer** all rejects on a rejection and gives values only if every input fulfills. allSettled waits for all outcomes and returns status records.

> **Interview Question** Why does await on a number pause? **Model answer** Await converts/adopts its operand as a promise and resumes through an asynchronous continuation, even for an immediate value.

The [forgotten-await experiment](../../solutions/ch09/examples/forgotten/run.js) has two paths. Returning the rejected promise lets the caller's `.catch()` handle it. Awaiting it inside the `try` transfers control to the local `catch`. This is why a database write or payment authorization must be awaited before reporting success.

### Mid-chapter tasks

**Fix forgotten await.** Make a caller return a rejected operation and prove its catch observes the failure. Hint: the promise must remain inside the try completion path. Difficulty: Easy. Reference: [await task](../../solutions/ch09/tasks/await.md).

**Choose a combinator.** A dashboard needs every service result, including failed services. Choose a combinator and define its response shape. Hint: partial success is useful here. Difficulty: Medium. Reference: [combinator task](../../solutions/ch09/tasks/combinators.md).

The executable task references are collected in [`solutions/ch09/tasks/answers.js`](../../solutions/ch09/tasks/answers.js) and verified by [`answers.test.js`](../../solutions/ch09/tasks/answers.test.js).

## Bounded concurrency, cancellation, and event sources

Starting one promise per row can overwhelm a database pool or remote service. A concurrency limiter runs a fixed number of workers over an indexed input and writes results to their original positions. AbortController carries a cancellation signal through APIs that support it. A timeout can abort fetch, but a timer racing a promise does not stop the underlying work unless that work receives the signal. Retries should be limited to transient, safe operations, bounded by attempts and elapsed time, and include backoff with jitter to avoid synchronized retry storms.

An async iterable produces values over time and can be consumed with for await...of. EventEmitter is callback-based and can accumulate listeners if subscriptions are not removed. Use once for one-shot events and pair on with off or an AbortSignal for lifecycle management.

The [async iterator lifecycle experiments](../../solutions/ch09/examples/async-iterator-2/run.js) and [cleanup experiment](../../solutions/ch09/examples/async-iterator-3/run.js) show that generator code does not run when the generator object is created, and that early loop exit calls the generator's `return()` path. The [EventEmitter experiment](../../solutions/ch09/examples/events/run.js) shows synchronous listener invocation, one-shot `once`, and explicit listener removal.

<!-- source-file: solutions/ch09/examples/async-iterator-1/run.js -->

```js
async function* readPostedEntries() {
  yield "pay-201";
  await Promise.resolve();
  yield "pay-202";
}

for await (const paymentId of readPostedEntries()) console.log(paymentId);
```

Expected output

```text
pay-201
pay-202
```

The first yield suspends the generator until the consumer requests a value. After the consumer body finishes, for await requests the second value, which resumes only after the awaited promise job.

Unhandled rejections are a process-level reliability problem. A rejection with no handler can be reported after the current turn, and Node's default behavior is to raise an uncaught exception for an unhandled rejection. Attach a handler at the boundary that can make a meaningful decision. A process-wide unhandledRejection handler is useful for telemetry and controlled shutdown, but it does not make continuing in an unknown state safe. A forgotten await also detaches a rejection from a surrounding try/catch.

```text
async iterable next() ─► await loop body ─► request next item
EventEmitter emit()   ─► synchronous listeners in registration order
unhandled rejection   ─► host reports after promise jobs are processed
```

> **Warning** Do not mark an operation successful before awaiting it. A missing await can let a request return success while the database write later fails.

> **Interview Question** Does a process-level rejection listener replace local error handling? **Model answer** No. It can record the unhandled failure and initiate shutdown, but it cannot recover the lost operation context or guarantee the process remains consistent.

```text
input items ─► shared next index ─► worker 1 ─┐
                              ├── worker 2 ─┼─► results[index]
                              └── worker N ─┘
active workers ≤ configured limit
```

> **Common misconception** A timeout race cancels a request. It only stops waiting unless the request is also given an abort signal.

> **Idiomatic way** Pass an AbortSignal from the caller down to fetch and stop retries when the signal is aborted.

> **Interview Question** Why preserve result indexes in a worker pool? **Model answer** Tasks finish in arbitrary order, while callers often expect output to correspond to the original input order.

> **Interview Question** Why add jitter to retry backoff? **Model answer** It spreads synchronized retries across time and reduces load spikes when a shared dependency recovers.

> **Interview Question** Why should retry policy be outside a money-moving operation? **Model answer** A retry can repeat side effects. Reads are usually safe to replay; writes need an idempotency key or a transaction protocol that makes replay return the original result rather than create a second transfer.

### Task: bound a payment lookup fan-out

Implement a worker pool with a configurable positive limit. Requirements: preserve input ordering, do not exceed the limit, and reject on worker failure. Hint: workers can claim a shared next index. Difficulty: Hard. Reference: [concurrency task](../../solutions/ch09/tasks/concurrency.md).

## Chapter project: Concurrent API-client library

Implement a reusable bounded mapper, retry helper, and JSON GET client with an abortable whole-request deadline. The learner-facing requirements, complete tree, signatures, step guide, and acceptance commands are in [the project specification](../../projects/ch09-concurrent-client/README.md). The [reference solution](../../solutions/ch09/project/README.md) runs deterministic tests with fake responses and injected sleeps; it makes no network requests.

<!-- source-file: solutions/ch09/examples/project-demo/run.js -->

```js
import "../../project/src/cli.js";
```

Expected output

```text
PAY-1
PAY-2
PAY-3
```

## Recap

- A promise settles once and adopts promises or thenables passed to resolve.
- then returns a new promise and propagates thrown errors as rejection.
- Combinators differ in when they settle and what result they return.
- Await is asynchronous composition, not a thread or blocking wait.
- forEach ignores async callback promises.
- Promise.all does not cancel its inputs.
- Bound fan-out, pass cancellation signals, and cap retries.
- A fetch timeout must abort the underlying request and include body consumption and backoff in its budget.
- Remove event listeners when their owner is done.

## Self-check quiz

1. Predict the output of the executor and then-handler puzzle.
2. Why does Promise.all preserve value order when tasks complete out of order?
3. What does a catch callback's return do to the chain?
4. Why does a timeout need AbortController to stop fetch?
5. What makes an unbounded Promise.all risky for a large input?

<details><summary>Answers</summary>

1. executor, caller, reaction saved. Executors run synchronously and handlers run as jobs.
2. Aggregate results are indexed by input order, not completion order.
3. A returned value fulfills the next promise. A thrown error rejects it. A returned promise is adopted.
4. Racing only changes which result the caller awaits. AbortSignal asks fetch to stop the underlying request.
5. It can create too many simultaneous requests and exhaust sockets, connection pools, memory, or downstream capacity.

</details>

## Further reading

- [MDN: Promise](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Promise) and [async functions](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/async_function)
- [Promises/A+](https://promisesaplus.com/) for the interoperable resolution contract. ECMAScript adds built-in combinators and job scheduling.
- [Node.js AbortController](https://nodejs.org/api/globals.html#class-abortcontroller), [events](https://nodejs.org/api/events.html), and [timers/promises](https://nodejs.org/api/timers.html)
- [javascript.info: Promises](https://javascript.info/promise-basics) and [async/await](https://javascript.info/async-await)
- [Vitest](https://vitest.dev/) and [Node test runner](https://nodejs.org/api/test.html) for tests used later in the course.
