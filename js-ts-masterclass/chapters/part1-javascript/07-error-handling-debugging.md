# 07 · Error Handling and Debugging

## Overview

Errors are control-flow signals with diagnostic data. Reliable services classify failures, add context at boundaries, and decide once whether to recover or report. This chapter builds those habits before HTTP frameworks introduce their own error pipelines.

## Learning objectives

- Distinguish thrown values, rejected promises, and returned error data.
- Explain how try, catch, and finally interact with returns and throws.
- Create error classes with stable codes and causal chains.
- Debug with stack traces, source maps, breakpoints, and targeted logging.
- Keep error handling at the layer that has enough context to act.

## The control-flow model

When a throw occurs, JavaScript searches outward through active execution contexts for a matching catch. For an async function, a throw becomes rejection of the promise it returns. Finally executes as control leaves try, whether the body returns, throws, or completes normally.

~~~text
try body ──throw──► nearest catch ──► recover, translate, or rethrow
   │                      ▲
   └──── finally always runs
              └─ return/throw here replaces the pending completion
~~~

### Predict the output 1

<!-- source-file: solutions/ch07/examples/error-1/run.js -->
~~~js
try {
  throw new RangeError("amount outside limit");
} catch (error) {
  console.log(error.name);
}
~~~

<details><summary>Answer and reasoning</summary>

RangeError. Throw transfers control to the nearest enclosing catch. The error object retains its subclass name.
</details>

### Predict the output 2

<!-- source-file: solutions/ch07/examples/error-2/run.js -->
~~~js
function reserve() {
  try {
    return "accepted";
  } finally {
    console.log("release lock");
  }
}
console.log(reserve());
~~~

<details><summary>Answer and reasoning</summary>

release lock, then accepted. The return is pending while finally runs. Finally completes normally, so the pending return reaches the caller.
</details>

### Predict the output 3

<!-- source-file: solutions/ch07/examples/error-3/run.js -->
~~~js
function status() {
  try {
    return "committed";
  } finally {
    return "overridden";
  }
}
console.log(status());
~~~

<details><summary>Answer and reasoning</summary>

overridden. The return inside finally replaces the pending return. A throw in finally can likewise replace an earlier result or error.
</details>

<!-- source-file: solutions/ch07/examples/error-1/run.js -->
~~~js
try {
  throw new RangeError("amount outside limit");
} catch (error) {
  console.log(error.name);
}
~~~

Expected output

~~~text
RangeError
~~~

Why it works this way: the language models throw and return as abrupt completions. Finally runs during completion processing. This guarantees cleanup but means a new abrupt completion from finally takes precedence.

> **Common misconception** A catch catches errors from callbacks scheduled later. It catches throws only while the guarded synchronous operation is active. Await the promise inside try or attach a rejection handler.

> **Idiomatic way** Keep finally for cleanup. Do not return or throw from it unless replacing the pending result is deliberate.

> **Interview Question** Why can finally change a function's result? **Model answer** Its own return or throw is a later abrupt completion, so it replaces the earlier pending completion.

### Task: cleanup without replacing a result

Write a resource wrapper that always closes a mock resource after success or failure. Requirements: use finally for cleanup and do not return from it. Expected trace: acquire, close, then result. Hint: the operation result stays pending during cleanup. Difficulty: Easy. Reference: [cleanup task](../../solutions/ch07/tasks/finally.md).

## Error objects and asynchronous boundaries

Use Error instances for stack traces and consistent classification. A domain error can expose a stable code while keeping its message readable. When translating an error, retain the underlying failure with cause. Do not expose raw database messages to API clients. JavaScript permits throwing any value, so defensive boundary code should narrow unknown values, while application code should throw Error objects.

~~~text
database failure ──cause──► application error ──safe mapping──► HTTP response
 raw diagnostics          stable code/context                   no internals
~~~

### Predict the output 1

<!-- source-file: solutions/ch07/examples/cause-1/run.js -->
~~~js
const root = new Error("connection reset");
const wrapped = new Error("could not load account", { cause: root });
console.log(wrapped.message, wrapped.cause.message);
~~~

<details><summary>Answer and reasoning</summary>

could not load account connection reset. The wrapper adds context, and cause retains the lower-level failure.
</details>

### Predict the output 2

<!-- source-file: solutions/ch07/examples/async-2/run.js -->
~~~js
async function readBalance() {
  throw new Error("ledger unavailable");
}
try {
  await readBalance();
} catch (error) {
  console.log(error.message);
}
~~~

<details><summary>Answer and reasoning</summary>

ledger unavailable. Throw from an async function rejects its returned promise. Await rethrows at this point, where the surrounding catch can handle it.
</details>

### Predict the output 3

<!-- source-file: solutions/ch07/examples/async-3/run.js -->
~~~js
process.on("unhandledRejection", (error) => {
  console.log("async rejection:", error.message);
});
async function readBalance() {
  throw new Error("ledger unavailable");
}
try {
  readBalance();
  console.log("request started");
} catch {
  console.log("caught");
}
~~~

<details><summary>Answer and reasoning</summary>

request started, then async rejection: ledger unavailable. A process-level listener makes the rejection visible for this deterministic experiment. The call returns a rejected promise. The synchronous catch has already ended before rejection handling is scheduled. In production, leaving a rejection unhandled is a defect and Node's policy can terminate the process.
</details>

<!-- source-file: solutions/ch07/examples/cause-1/run.js -->
~~~js
const root = new Error("connection reset");
const wrapped = new Error("could not load account", { cause: root });
console.log(wrapped.message, wrapped.cause.message);
~~~

Expected output

~~~text
could not load account connection reset
~~~

Why it works this way: errors cross abstraction boundaries. cause preserves the causal chain without requiring upper layers to parse lower-layer message text. AggregateError groups multiple failures, for example rejected inputs to Promise.any.

> **Common misconception** Catching every error and returning an empty object is graceful handling. It hides failed invariants and converts failure into misleading success.

> **Rule of Thumb** Catch only when the current layer can recover, add useful context, or map a failure to a boundary contract.

> **Interview Question** What does Error cause provide? **Model answer** A higher-level error can add context while preserving the underlying failure for diagnostics.

### Task: preserve the failure chain

Wrap a simulated file-read failure in a configuration error. Expose CONFIG_READ_FAILED and preserve the original cause. Hint: use the Error constructor options. Difficulty: Medium. Reference: [cause task](../../solutions/ch07/tasks/causes.md).

## Debugging with evidence

Start with the exact stack and the first application frame. Inspect values where an invariant first becomes false. A breakpoint exposes lexical locals without adding a permanent log. Structured logs should contain safe fields and stable identifiers, not secrets or entire request bodies. Source maps connect emitted JavaScript back to authored TypeScript. Node's inspector can be opened with the inspect flag and attached to browser DevTools.

~~~text
reproduce ─► stop at first bad state ─► inspect inputs and invariants
                                         ├─ fix cause
                                         └─ add regression test
~~~

<!-- source-file: solutions/ch07/examples/debug-1/run.js -->
~~~js
const error = new TypeError("currency must be a string");
console.log(error instanceof Error, error.name, error.message);
~~~

Expected output

~~~text
true TypeError currency must be a string
~~~

Why it works this way: stacks capture a path when an error is created or thrown, but their details vary with runtime and build. Test stable behavior such as type and code, rather than the whole stack string.

> **Common misconception** More logs always improve production debugging. Excess logs add noise, can leak data, and consume CPU. Log a decision where the owning layer makes it.

> **Idiomatic way** Reproduce, inspect the first violated invariant, fix it, then add a test that fails before the fix.

> **Interview Question** Why is throwing a string a poor practice? **Model answer** It lacks standard Error fields such as name and stack, making diagnosis and classification inconsistent.

### Task: turn a stack into a regression test

Add a test for a malformed JSON parser that checks its stable error code and preserved cause. Do not compare stack text. Difficulty: Medium. Reference: [debugging task](../../solutions/ch07/tasks/debugging.md).

## Chapter project: Resilient file-processing tool

Build a CLI that reads newline-delimited payment records, validates each line, writes accepted records, and reports rejected lines. Follow the complete file list and milestones in [the reference project specification](../../solutions/ch07/project/README.md). Continue after malformed rows but fail the process when input or output cannot be opened. Distinguish I/O failures, bad records, and programming defects.

## Recap

- Throws unwind to the nearest active catch.
- Async throws reject the function's returned promise.
- Await makes a rejection observable as a throw at that expression.
- Finally always runs and can replace a pending result.
- Error subclasses and codes make classification stable.
- Causes preserve context across abstraction boundaries.
- Debug the first violated invariant and protect it with a regression test.

## Self-check quiz

1. Predict the output when finally returns after try already returned.
2. Why does a synchronous catch miss a later promise rejection?
3. What should a service preserve when wrapping a lower-level error?
4. Why should tests avoid asserting exact stack traces?
5. At which layer should an error become an HTTP response?

<details><summary>Answers</summary>

1. The finally return replaces the earlier return.
2. The current stack has left try. Await within try or attach a rejection handler.
3. The original as cause and stable application context.
4. Stack paths and wording vary across runtime and build. Assert contract behavior.
5. At the HTTP boundary, which can map application failures to safe status and response fields.
</details>

## Further reading

- [MDN: Error](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Error) and [try...catch](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/try...catch)
- [ECMAScript specification: try statement](https://tc39.es/ecma262/#sec-try-statement). Read the completion-record rules to see why finally can override an earlier return.
- [Node.js errors](https://nodejs.org/api/errors.html) and [debugger](https://nodejs.org/api/debugger.html)
- [javascript.info: Error handling](https://javascript.info/try-catch)
- [Vitest](https://vitest.dev/), [Express](https://expressjs.com/), and [NestJS](https://docs.nestjs.com/) error boundaries in later parts.
