# 03 · Functions, Closures and this

## Overview

Functions are values in JavaScript. They can be stored, passed, returned, and invoked later. Lexical environments give closures their power. A separate this binding follows call-site rules for ordinary functions and definition-site rules for arrows. These facts matter in callbacks, caches, and backend request handlers.

## Learning objectives

- Choose declarations, expressions, and arrows based on their semantics.
- Use default and rest parameters and understand arguments.
- Explain closures, private state, stale values, and memory retention.
- Derive this for plain calls, methods, call/apply/bind, new, and arrows.
- Compose higher-order functions while controlling side effects and recursion.

## Function values and parameters

Declarations are initialized during declaration instantiation. Expressions get their function value when execution reaches them. Arrows have lexical this, no own arguments, and cannot be constructors. Ordinary functions get this from their invocation. Defaults apply for missing or undefined arguments, not null. Rest parameters create an array of remaining arguments.

<!-- source-file: solutions/ch03/examples/function-forms/run.js -->
~~~js
function formatTransfer(id, currency = "USD", ...labels) {
  return id + " " + currency + " [" + labels.join(",") + "]";
}
const quote = (amount) => amount * 2;
console.log(formatTransfer("tr-9", undefined, "priority", "review"));
console.log(quote(12));
~~~

Expected output

~~~text
tr-9 USD [priority,review]
24
~~~

Why it works this way: JavaScript treats functions as objects that can be passed as values. Default parameters initialize missing and undefined arguments. Arrows are concise functions with intentionally different receiver behavior.

> **Common misconception** An arrow is not just shorter function syntax. It differs in this, arguments, prototype, and constructor behavior.

> **Idiomatic way** Prefer explicit parameters and return values. Use arguments when maintaining a legacy variadic interface.

### Task: normalize a command

Write normalizeCommand(name, ...flags) that lowercases the name and returns a copied flag list. Missing name is an error. Example: TRANSFER and dry-run become transfer:dry-run. Hint: avoid mutating the caller's array. Difficulty: Easy. Reference: [Chapter 03 tasks](../../solutions/ch03/tasks/functions.md).

## Closures and retained environments

A closure is a function with access to lexical bindings from the environment where it was created. The engine retains the bindings reachable through a live closure. Returning a function does not copy all outer variables. Closures support private state, but long-lived callbacks can retain large objects or stale snapshots.

~~~text
makeCounter call environment
┌────────────────────────────┐
│ count binding = 0          │◄──────┐
│ returned increment closure │───────┘ accesses binding
└────────────────────────────┘
The outer call returns. A reachable closure keeps its needed binding alive.
~~~

### Predict the output 1

<!-- source-file: solutions/ch03/examples/closure-1/run.js -->
~~~js
function makeCounter() {
  let count = 0;
  return () => ++count;
}
const next = makeCounter();
console.log(next(), next());
~~~

<details><summary>Answer and reasoning</summary>

Output is 1 2. The closure reads and updates the same count binding on each invocation.
</details>

### Predict the output 2

<!-- source-file: solutions/ch03/examples/closure-2/run.js -->
~~~js
function buildReader() {
  let status = "queued";
  const read = () => status;
  status = "posted";
  return read;
}
console.log(buildReader()());
~~~

<details><summary>Answer and reasoning</summary>

Output is posted. The closure retains a binding, not a frozen copy. The binding changes before the returned function runs.
</details>

### Predict the output 3

<!-- source-file: solutions/ch03/examples/closure-3/run.js -->
~~~js
function makePair() {
  let current = "first";
  return { read: () => current, write: (value) => { current = value; } };
}
const pair = makePair();
pair.write("second");
console.log(pair.read());
~~~

<details><summary>Answer and reasoning</summary>

Output is second. Both functions access the same private binding from one call to makePair.
</details>

<!-- source-file: solutions/ch03/examples/closure-experiment/run.js -->
~~~js
let latestBalance = 40;
const snapshot = latestBalance;
const readLive = () => latestBalance;
const readSnapshot = () => snapshot;
latestBalance = 55;
console.log(readLive(), readSnapshot());
~~~

Expected output

~~~text
55 40
~~~

The live closure reads the source binding. The snapshot closure reads a different binding initialized earlier.

> **Common misconception** Closures capture values once. They retain access to bindings. A snapshot becomes stale because a separate variable was assigned.

> **Warning** A listener closure can retain request buffers or large service objects after a request. Remove listeners or capture only the small data needed.

> **Interview Question** What is a closure? **Model answer** A function that can access lexical bindings from where it was created, including after the outer call returned.

> **Interview Question** How can a closure retain memory? **Model answer** Reachable bindings and objects remain reachable through the closure, so garbage collection cannot reclaim them.

> **Interview Question** What makes a closure stale? **Model answer** A callback reads an earlier snapshot or state instead of consulting the current source.

### Task: bounded memoization

Memoize a deterministic numeric function with a private cache capped at 100 entries. State your eviction policy and prove that repeated input avoids recomputation. Hint: closures can own the cache, but cache lifetime must be explicit. Difficulty: Hard. Reference: [Chapter 03 memoization task](../../solutions/ch03/tasks/memoize.md).

## The this binding

For ordinary functions, determine this from the call expression. A plain call has undefined this in strict code. A property call supplies the base object. call and apply set it explicitly. bind returns a new function with fixed this and optional leading arguments. new creates an instance and invokes the constructor with that instance as this. Arrows inherit this from the surrounding lexical environment. ESM and class bodies are strict. Top-level ESM this is undefined.

~~~text
ordinary function this
plain call ───────► undefined in strict mode
object.method() ──► object
call/apply ───────► explicit receiver
new Function() ───► fresh instance
arrow ────────────► surrounding lexical this
~~~

### Predict the output 1

<!-- source-file: solutions/ch03/examples/this-1/run.js -->
~~~js
"use strict";
const wallet = { balance: 7, read() { return this.balance; } };
console.log(wallet.read());
~~~

<details><summary>Answer and reasoning</summary>

Output is 7. The property call passes wallet as the method's receiver.
</details>

### Predict the output 2

<!-- source-file: solutions/ch03/examples/this-2/run.js -->
~~~js
"use strict";
function read(prefix) { return prefix + this.balance; }
const wallet = { balance: 7 };
console.log(read.call(wallet, "USD "));
console.log(read.apply(wallet, ["EUR "]));
~~~

<details><summary>Answer and reasoning</summary>

Output is USD 7, then EUR 7. call takes individual arguments after its receiver. apply takes an array-like argument list. Both set this to wallet.
</details>

### Predict the output 3

<!-- source-file: solutions/ch03/examples/this-3/run.js -->
~~~js
function Receipt(id) { this.id = id; }
Receipt.prototype.label = function () { return this.id; };
const BoundReceipt = Receipt.bind({ id: "ignored" }, "rc-3");
console.log(new BoundReceipt().label());
~~~

<details><summary>Answer and reasoning</summary>

Output is rc-3. When a bound function is called with new, the new instance becomes this. The bound receiver is ignored but the bound first argument remains.
</details>

<!-- source-file: solutions/ch03/examples/this-experiment/run.js -->
~~~js
const account = {
  balance: 80,
  readLater() { return () => this.balance; },
};
const callback = account.readLater();
const detached = account.readLater;
console.log(callback());
try { detached()(); }
catch (error) { console.log(error.name); }
~~~

Expected output

~~~text
80
TypeError
~~~

The returned arrow inherits account as this. The detached method is called as a plain function. It tries to read balance from undefined and throws.

> **Common mistake** Passing account.readLater as a callback removes the property-call receiver.

> **Idiomatic way** Use an arrow wrapper or bind when a callback needs an instance. Use an ordinary method when callers should supply the receiver.

> **Interview Question** Can bind change an arrow's this? **Model answer** No. Arrow this is lexical, so call, apply, and bind cannot replace it.

> **Interview Question** What does new do to this? **Model answer** It creates an object with the constructor prototype, invokes the constructor with that object as this, and returns it unless the constructor returns another object.

> **Interview Question** Why can a class method fail as a callback? **Model answer** Its receiver is supplied by its invocation, not permanently stored with the method.

### Task: safe callback registration

Pass a balance reader safely using both an arrow wrapper and bind. For balance 90, each returns 90. Hint: test after detaching the method. Difficulty: Medium. Reference: [Chapter 03 callback task](../../solutions/ch03/tasks/this-callback.md).

## Higher-order functions, purity, and recursion

Higher-order functions accept or return functions. Currying turns a multi-argument function into a sequence of functions. Composition connects output to input. Memoization caches results and therefore trades memory for computation. Pure functions depend only on inputs and avoid changing outside state. Keep I/O, clocks, randomness, and logging near application edges. Recursive calls consume stack frames, so use a depth bound or an iterative algorithm for untrusted input.

<!-- source-file: solutions/ch03/examples/higher-order/run.js -->
~~~js
const addTax = (rate) => (subtotal) => subtotal + subtotal * rate;
const standardRate = addTax(0.08);
console.log(standardRate(100));
~~~

Expected output

~~~text
108
~~~

> **Rule of Thumb** Measure before memoizing. Decide cache key, capacity, and lifetime before keeping results.

### Task: compose a pricing pipeline

Compose a pure subtotal function and a fixed-fee function. Line totals 500 and 250 cents plus 75 cents fee return 825. Hint: pass values rather than shared mutable state. Difficulty: Medium. Reference: [Chapter 03 composition task](../../solutions/ch03/tasks/composition.md).

## Chapter project: Event emitter and middleware pipeline

### Goals and functional requirements

1. Register and remove event listeners.
2. Emit over a snapshot so listener mutation during dispatch has defined behavior.
3. Support middleware that calls next exactly once.
4. Keep listener state private in a closure and test receiver loss.

Non-functional requirements: deterministic order, explicit cleanup, node:test coverage, and useful errors.

### File tree and file responsibilities

~~~text
ch03-event-pipeline/
├── package.json
├── README.md
├── src/emitter.js
├── src/pipeline.js
├── src/cli.js
└── test/event-pipeline.test.js
~~~

- package.json declares ESM and scripts, without unrelated dependencies.
- README.md explains registration, removal, and next behavior. It must not duplicate implementations.
- src/emitter.js exports createEmitter() with on, off, emit methods. It owns private listener state and must not expose the backing Map.
- src/pipeline.js exports composeMiddleware(middleware, handler). It prevents repeated next calls and must not depend on globals.
- src/cli.js exports main() and runs a deterministic example. It must not contain reusable pipeline logic.
- test/event-pipeline.test.js covers listener order, removal, error behavior, and receiver loss. It must not use real timers.

### Build guide and acceptance

1. Keep listener arrays in a closure-owned Map.
2. Return an unsubscribe function from registration.
3. Copy listeners before emit.
4. Compose middleware with an index that rejects a second next call.
5. Test order and failure paths.

Acceptance: npm test passes and npm start prints listeners in registration order. Stretch goals: once listeners; async middleware with explicit error forwarding; listener-count warning. Reference: [solutions/ch03/project](../../solutions/ch03/project/README.md).

## Recap

- Function forms differ in initialization and receiver behavior.
- Closures retain access to lexical bindings.
- Long-lived closures can retain memory or stale snapshots.
- Ordinary function this follows the call form.
- Arrow this is lexical and cannot be rebound.
- Higher-order utilities need clear state, side-effect, and cache lifetimes.

## Self-check quiz

1. Predict both results from the counter puzzle.
2. Predict wallet.read when its balance is 7.
3. What does bind fix?
4. Why can a closure outlive its creator call?
5. Why can memoization increase memory use?

<details><summary>Answers</summary>

1. 1 and 2. Both invocations update the same retained binding.
2. 7 because the property call supplies wallet as this.
3. It creates a new function with a fixed receiver and optional leading arguments.
4. The returned function remains reachable and retains access to its lexical bindings.
5. Cached keys and results remain reachable while the memoized function retains its cache.
</details>

## Further reading

- [MDN: Functions](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions)
- [MDN: this](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/this)
- [ECMAScript specification](https://tc39.es/ecma262/) — search Call and OrdinaryCallBindThis.
- [javascript.info: Arrow functions](https://javascript.info/arrow-functions)
- [Node.js EventEmitter](https://nodejs.org/api/events.html)
