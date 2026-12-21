# 08 · The Event Loop and Asynchronous JavaScript

## Overview

Node can run one JavaScript callback at a time on its main thread while overlapping network and file operations. Understanding the event loop explains why some work is responsive, why other work freezes every request, and why a tiny ordering puzzle can have different answers in a browser and Node. This is a runtime chapter. We use Node 26.15.1 and label each runtime-specific result.

## Learning objectives

- Trace synchronous code, task callbacks, promise jobs, and Node next-tick callbacks.
- Name the libuv phases and explain where timers, I/O, and immediates run.
- Explain why non-blocking I/O does not make CPU-heavy JavaScript parallel.
- Measure event-loop delay and identify starvation and blocking.
- Use callback APIs and worker threads at the right boundary.
- Predict deterministic output before running an event-loop example.

## One JavaScript thread, several queues

The call stack holds currently executing JavaScript frames. The heap holds objects and closures. The host runtime performs or coordinates external work, then makes callbacks eligible to run. Promise reactions and queueMicrotask jobs run at microtask checkpoints. Node also has a next-tick queue, which has priority at checkpoints reached from ordinary CommonJS callbacks. At top-level ESM evaluation, promise microtasks can run before process.nextTick because module evaluation itself is asynchronous. Therefore examples state their entry point when that distinction matters.

~~~text
             ┌──────────────┐
             │ JavaScript   │
             │ call stack   │
             └──────┬───────┘
                    │ empty / callback returns
          ┌─────────▼─────────┐
          │ microtask checkpoint│◄── promise jobs, queueMicrotask
          └─────────┬─────────┘
                    │ Node also drains nextTick queue by its rules
          ┌─────────▼─────────┐
          │ libuv event-loop   │── timers / I/O / check / close
          └─────────┬─────────┘
                    └── selects another eligible callback
~~~

### Predict the output 1

<!-- source-file: solutions/ch08/examples/puzzle-01/run.js -->
~~~js
console.log("authorize");
console.log("write ledger");
~~~

<details><summary>Answer and reasoning</summary>

authorize, then write ledger. Both calls are on the current stack. Nothing is asynchronous merely because Node is a server runtime.
</details>

### Predict the output 2

<!-- source-file: solutions/ch08/examples/puzzle-02/run.js -->
~~~js
console.log("start");
setTimeout(() => console.log("timer"), 0);
console.log("finish current stack");
~~~

<details><summary>Answer and reasoning</summary>

start, finish current stack, timer. A zero delay makes a timer eligible after a threshold. It does not interrupt synchronous execution.
</details>

### Predict the output 3

<!-- source-file: solutions/ch08/examples/puzzle-03/run.js -->
~~~js
console.log("stack");
setTimeout(() => console.log("timer"), 0);
Promise.resolve().then(() => console.log("promise job"));
~~~

<details><summary>Answer and reasoning</summary>

stack, promise job, timer. Once the stack finishes, Node drains promise jobs before continuing into a later timer callback.
</details>

### Predict the output 4

<!-- source-file: solutions/ch08/examples/puzzle-04/run.js -->
~~~js
Promise.resolve().then(() => {
  console.log("promise A");
  queueMicrotask(() => console.log("microtask C"));
});
Promise.resolve().then(() => console.log("promise B"));
~~~

<details><summary>Answer and reasoning</summary>

promise A, promise B, microtask C. A and B were queued first, in that order. A queues C at the tail while it runs, so C follows B.
</details>

### Predict the output 5

<!-- source-file: solutions/ch08/examples/puzzle-05/run.js -->
~~~js
async function authorize() {
  console.log("inside before await");
  await Promise.resolve();
  console.log("inside after await");
}
console.log("caller before");
authorize();
console.log("caller after");
~~~

<details><summary>Answer and reasoning</summary>

caller before, inside before await, caller after, inside after await. Calling an async function runs synchronously until its first suspension. Await schedules the continuation as a promise job, even when its value is already fulfilled.
</details>

### Predict the output 6

<!-- source-file: solutions/ch08/examples/puzzle-06/run.js -->
~~~js
async function check() {
  console.log("before");
  await 42;
  console.log("after");
}
check();
console.log("outside");
~~~

<details><summary>Answer and reasoning</summary>

before, outside, after. Await accepts non-promises. The value is treated like a fulfilled promise, but the async continuation still resumes asynchronously.
</details>

### Predict the output 7

<!-- source-file: solutions/ch08/examples/puzzle-07/run.js -->
~~~js
async function settle(label) {
  console.log(label + " start");
  await 0;
  console.log(label + " end");
}
settle("A");
settle("B");
~~~

<details><summary>Answer and reasoning</summary>

A start, B start, A end, B end. Both calls run to their awaits before either continuation is queued to resume.
</details>

### Predict the output 8

<!-- source-file: solutions/ch08/examples/puzzle-08/run.js -->
~~~js
await Promise.resolve();
console.log("module body");
process.nextTick(() => console.log("nextTick"));
Promise.resolve().then(() => console.log("promise"));
~~~

<details><summary>Answer and reasoning</summary>

On Node 26 ESM after the explicit await, output is module body, promise, nextTick. Resuming after await runs in a promise continuation. The promise job drains before the next-tick callback queued from that continuation. At an ordinary CommonJS top level, nextTick is usually drained before promise jobs. The checkpoint context matters.
</details>

### Predict the output 9

<!-- source-file: solutions/ch08/examples/puzzle-09/run.js -->
~~~js
setTimeout(() => {
  console.log("timer callback");
  process.nextTick(() => console.log("next tick from timer"));
  Promise.resolve().then(() => console.log("promise from timer"));
}, 0);
~~~

<details><summary>Answer and reasoning</summary>

timer callback, next tick from timer, promise from timer. After the timer callback returns, Node drains its next-tick queue before promise jobs scheduled by that callback.
</details>

### Predict the output 10

<!-- source-file: solutions/ch08/examples/puzzle-10/run.js -->
~~~js
import { readFile } from "node:fs";
readFile(new URL(import.meta.url), () => {
  setTimeout(() => console.log("timer from I/O"), 0);
  setImmediate(() => console.log("immediate from I/O"));
});
~~~

<details><summary>Answer and reasoning</summary>

immediate from I/O, then timer from I/O. The read callback runs in an I/O callback context. The check phase runs setImmediate callbacks after poll callbacks, before a later timer turn. This ordering is stable for this placement, unlike scheduling the pair at top level.
</details>

### Predict the output 11

<!-- source-file: solutions/ch08/examples/puzzle-11/run.js -->
~~~js
let remaining = 3;
function microtask() {
  console.log("job " + remaining);
  remaining -= 1;
  if (remaining > 0) queueMicrotask(microtask);
}
queueMicrotask(microtask);
setTimeout(() => console.log("timer"), 0);
~~~

<details><summary>Answer and reasoning</summary>

job 3, job 2, job 1, timer. Each microtask schedules another microtask, and the runtime drains the microtask queue before returning to a timer callback. An unbounded version would starve timers indefinitely.
</details>

### Predict the output 12

<!-- source-file: solutions/ch08/examples/puzzle-12/run.js -->
~~~js
Promise.resolve().then(() => {
  console.log("first reaction");
  process.nextTick(() => console.log("nextTick requested inside reaction"));
});
Promise.resolve().then(() => console.log("second reaction"));
~~~

<details><summary>Answer and reasoning</summary>

first reaction, second reaction, nextTick requested inside reaction. Node drains the current promise-job queue to its checkpoint boundary. A nextTick requested while that drain is active does not interrupt the already-running microtask queue.
</details>

### Predict the output 13

<!-- source-file: solutions/ch08/examples/puzzle-13/run.js -->
~~~js
const callbacks = [];
function record(label) {
  callbacks.push(label);
  if (callbacks.length === 2) console.log(callbacks.toSorted().join(", "));
}
setImmediate(() => record("check phase"));
setTimeout(() => record("timer phase"), 0);
~~~

<details><summary>Answer and reasoning</summary>

The two callbacks may run in either order when scheduled from the main module. The program sorts the labels before printing, so its stored output is deterministic and does not pretend their execution order is guaranteed. For a stable execution order, schedule both from an I/O callback as puzzle 10 does.
</details>

### Predict the output 14

<!-- source-file: solutions/ch08/examples/puzzle-14/run.js -->
~~~js
const thenable = {
  then(resolve) {
    console.log("then called");
    resolve("ready");
  },
};
async function inspect() {
  console.log("before");
  console.log("value", await thenable);
}
inspect();
console.log("after call");
~~~

<details><summary>Answer and reasoning</summary>

before, after call, then called, value ready. Await adopts the thenable through promise resolution. Thenable assimilation is scheduled, and the awaiting function resumes only after adoption fulfills.
</details>

### Predict the output 15

<!-- source-file: solutions/ch08/examples/puzzle-15/run.js -->
~~~js
import { readFile } from "node:fs/promises";
console.log("start");
const text = await readFile(new URL(import.meta.url), "utf8");
console.log("loaded", text.includes("console.log"));
Promise.resolve().then(() => console.log("reaction"));
console.log("after scheduling reaction");
~~~

<details><summary>Answer and reasoning</summary>

start, loaded true, after scheduling reaction, reaction. Top-level await suspends module evaluation until file I/O completes. After it resumes, synchronous statements run until the stack ends, then the queued promise reaction runs.
</details>

## Node phases and non-blocking I/O

The useful libuv phase model is timers, pending callbacks, idle/prepare internals, poll, check, and close callbacks. Timers run after their thresholds become due, not at exact wall-clock deadlines. Poll processes I/O callbacks and may wait for work. Check runs setImmediate. Close callbacks deliver close events. Exact details can change with libuv and Node releases, so use the current Node documentation for timing-sensitive diagnostics. Browser tasks and rendering use the HTML event loop model. Node has no rendering phase and adds libuv phases, filesystem/network integration, and process.nextTick.

~~~text
┌ timers ─► pending callbacks ─► idle/prepare ─► poll ─► check ─► close ┐
└───────────────────────────────────────────────────────────────────────┘
 poll can wait for I/O; setImmediate callbacks run in check
 timer delay is a minimum eligibility threshold, not a deadline
~~~

Network sockets are generally readiness-driven by the operating system. Some filesystem and crypto work uses libuv's worker pool. The callback still runs on the JavaScript thread. One expensive callback blocks every other JavaScript callback on that thread. Worker threads execute JavaScript in separate isolates and are useful for CPU-heavy operations, with messaging and transfer costs.

### Runnable experiment: measure loop delay

<!-- source-file: solutions/ch08/examples/lag-experiment/run.js -->
~~~js
import { monitorEventLoopDelay } from "node:perf_hooks";
const histogram = monitorEventLoopDelay({ resolution: 10 });
histogram.enable();
const start = performance.now();
const timerPromise = new Promise((resolve) =>
  setTimeout(() => resolve(performance.now()), 5),
);
while (performance.now() - start < 35) {}
const firedAt = await timerPromise;
await new Promise((resolve) => setTimeout(resolve, 25));
histogram.disable();
console.log("timer-waited-for-block", firedAt - start >= 35);
console.log("histogram-recorded-delay", histogram.max > 0);
~~~

Expected output

~~~text
timer-waited-for-block true
histogram-recorded-delay true
~~~

The busy loop occupies the main JavaScript thread. The timer cannot run until it ends. The experiment prints thresholds instead of machine-dependent milliseconds. monitorEventLoopDelay samples timer delay and can expose a histogram in operational metrics.

## Starvation, callbacks, and worker threads

Recursive nextTick scheduling can prevent the event loop from reaching I/O phases. Recursive promise jobs can prevent timers and I/O callbacks from running. Treat this as starvation rather than parallel work. Callback APIs transfer control to the runtime and later call your function, which is inversion of control. Node's error-first callback convention puts an error in the first position. Prefer promises for new application code, and keep callback adapters at boundaries.

~~~js
import { readFile } from "node:fs";
readFile("payment.json", "utf8", (error, contents) => {
  if (error) {
    console.error("read failed", error.code);
    return;
  }
  console.log("characters", contents.length);
});
~~~

Do not use worker threads to make ordinary database calls faster. Use them when profiling shows CPU-bound JavaScript, such as a large deterministic report calculation. A worker does not remove algorithmic cost and needs bounded input, lifecycle control, and error handling.

> **Common misconception** Node is single-threaded. JavaScript callbacks usually execute one at a time on an isolate's thread, while the process and runtime can use operating-system and libuv threads for other work.

> **Common misconception** setTimeout(fn, 0) means run immediately. It means eligible after a minimum delay and after the current stack and higher-priority jobs permit progress.

> **Rule of Thumb** Keep each callback short. Move profiled CPU-heavy work to worker threads and bound the number of workers.

> **Interview Question** What is the call stack's role in async Node? **Model answer** It executes one JavaScript callback at a time on that isolate. Host operations can progress elsewhere, but their JavaScript callbacks wait until the current stack yields.

> **Interview Question** What does non-blocking I/O mean? **Model answer** The main JavaScript thread does not sit waiting for the operation. The OS or libuv coordinates the work and later makes a callback eligible. CPU-heavy JavaScript still blocks that thread.

> **Interview Question** When does setImmediate run? **Model answer** Its callback runs in Node's check phase, after poll callbacks in that loop turn. Its relation to setTimeout(0) from the main entry point is not fixed.

> **Interview Question** Why can nextTick starve I/O? **Model answer** If callbacks continually refill the higher-priority next-tick queue, Node cannot advance to the libuv phase that services I/O.

### Mid-chapter tasks

**Queue trace.** Rewrite puzzle 4 from memory, then add a reaction inside the first reaction. Show queue contents after each callback. Expected order: first, second, nested. Hint: newly queued jobs join the tail. Difficulty: Easy. Reference: [queue task](../../solutions/ch08/tasks/queue-trace.md).

**I/O scheduling.** Put timer and immediate scheduling inside a filesystem callback, then explain the observed output by phase. Hint: compare check with the next timers turn. Difficulty: Medium. Reference: [phase task](../../solutions/ch08/tasks/phases.md).

**Blocking diagnosis.** Run the lag experiment with a 5 ms and a 100 ms busy loop. Record how the timer is delayed and identify which callback cannot execute during the loop. Difficulty: Medium. Reference: [lag task](../../solutions/ch08/tasks/lag.md).

## Chapter project: Event-loop visualizer

Build a deterministic tracer that labels synchronous frames, next-tick callbacks, promise reactions, timers, I/O callbacks, and immediates. Its main report must avoid claiming an order where Node leaves one unspecified. The complete file structure, signatures, build guide, and acceptance checks are in [the project specification](../../solutions/ch08/project/README.md).

<!-- source-file: solutions/ch08/examples/project-demo/run.js -->
~~~js
import { buildTrace } from "../../project/src/trace.js";
for (const event of await buildTrace()) console.log(event);
~~~

Expected output

~~~text
stack:start
stack:end
microtask:promise
microtask:queueMicrotask
io:immediate
io:timer
~~~

## Recap

- JavaScript runs one callback at a time per isolate.
- The call stack must yield before queued callbacks execute.
- Promise jobs and queueMicrotask callbacks run at microtask checkpoints.
- Node's next-tick ordering depends on the checkpoint context.
- libuv phases coordinate timers, I/O, immediates, and closes.
- Timer delays are thresholds and are affected by blocking and load.
- I/O overlap does not make CPU-heavy JavaScript non-blocking.
- Worker threads can run CPU-bound JavaScript on separate isolates.

## Self-check quiz

1. Predict the order for synchronous logs, one promise reaction, and one timer.
2. Why can top-level ESM show a different nextTick/promise order than CommonJS?
3. What does a timer delay of zero guarantee?
4. How does recursive microtask scheduling starve I/O?
5. When should CPU work move to worker_threads?

<details><summary>Answers</summary>

1. Synchronous logs, promise reaction, timer.
2. Top-level ESM module evaluation is asynchronous and reaches a microtask checkpoint differently from a CommonJS top-level callback.
3. No immediate execution. It establishes a minimum eligibility delay, after which the loop must reach timer processing.
4. The runtime keeps draining microtasks before returning to ordinary loop phases.
5. After profiling identifies CPU-heavy JavaScript that blocks the event loop and can be isolated with bounded worker lifecycle and message sizes.
</details>

## Further reading

- [Node.js event loop guide](https://nodejs.org/en/learn/asynchronous-work/event-loop-timers-and-nexttick) and [timers API](https://nodejs.org/api/timers.html)
- [Node.js worker threads](https://nodejs.org/api/worker_threads.html), [perf_hooks](https://nodejs.org/api/perf_hooks.html), and [libuv design](https://docs.libuv.org/en/v1.x/design.html)
- [MDN: event loop](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Event_loop). Its browser task model is not the Node phase model.
- [ECMAScript jobs](https://tc39.es/ecma262/#sec-jobs-and-job-queues). The specification defines language-level jobs, while Node defines host scheduling and libuv integration.
- [javascript.info: event loop](https://javascript.info/event-loop)
