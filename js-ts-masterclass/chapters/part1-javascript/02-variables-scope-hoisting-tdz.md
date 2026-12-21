# 02 · Variables, Scope, Hoisting and the TDZ

## Overview

Before executing a function body, JavaScript creates an execution context and the bindings the code will use. Lexical structure determines which binding a name resolves to. The distinctions explain undefined reads, Temporal Dead Zone errors, shadowing, and the classic var loop-closure bug. This chapter treats those behaviors as rules you can trace.

## Learning objectives

- Trace global and function execution contexts and call-stack order.
- Explain creation and execution phases without treating hoisting as code movement.
- Resolve identifiers through lexical environments and shadowing.
- Predict var, function, expression, let, const, and class behavior.
- Explain the TDZ, typeof in the TDZ, and why let fixes loop closures.
- Distinguish module scope, global object properties, and strict-mode behavior.

## Execution contexts, creation, and the stack

An execution context is the engine's bookkeeping for running code. It includes the lexical environment used for identifier resolution, the variable environment used for var declarations, the current function and module state, and other specification-defined state. A global context starts a script or module. A function call pushes a function context. A direct eval can create an eval context with visibility into its caller. Strict eval declarations stay inside eval's environment. Indirect eval runs against the global environment.

Before statements execute, declarations are instantiated. Function declarations are available. A var binding exists and begins as undefined. Lexical bindings for let, const, and class exist but remain uninitialized until their declaration is evaluated. Execution then proceeds in statement order. This is why the usual shorthand "hoisting moves declarations to the top" is misleading. The engine creates bindings; it does not move source text.

~~~text
call stack, top first
┌────────────────────┐
│ settle() context   │  local bindings and current statement
├────────────────────┤
│ caller context     │  paused at call site
├────────────────────┤
│ global/module      │  program environment
└────────────────────┘
Each call pushes a context. Return pops it and resumes its caller.
~~~

### Predict the output 1

<!-- source-file: solutions/ch02/examples/context-1/run.js -->
~~~js
console.log("A");
function settle() { console.log("C"); }
settle();
console.log("B");
~~~

<details><summary>Answer and reasoning</summary>

The output is A, C, B. The global context executes A and calls settle. A function context is pushed, prints C, returns and is popped. The caller resumes and prints B.
</details>

### Predict the output 2

<!-- source-file: solutions/ch02/examples/context-2/run.js -->
~~~js
console.log(read());
function read() { return balance; }
var balance = 12;
console.log(read());
~~~

<details><summary>Answer and reasoning</summary>

The output is undefined, then 12. During declaration instantiation the function binding exists and var balance is initialized to undefined. The first call can find balance, but its assignment statement has not run. The later call sees 12.
</details>

### Predict the output 3

<!-- source-file: solutions/ch02/examples/context-3/run.js -->
~~~js
function walk(n) {
  if (n === 0) { console.log("base"); return; }
  console.log("enter " + n);
  walk(n - 1);
  console.log("exit " + n);
}
walk(2);
~~~

<details><summary>Answer and reasoning</summary>

The output is enter 2, enter 1, base, exit 1, exit 2. Each call has its own n binding. The calls descend until the base case, then return in last-in-first-out order. Unbounded recursion keeps pushing contexts until RangeError: Maximum call stack size exceeded.
</details>

The experiment below is direct eval in a strict ESM module. Its var declaration stays in the eval context. A Function constructor creates a separate function context and resolves unqualified globals in the global environment, as shown in the third puzzle.

<!-- source-file: solutions/ch02/examples/context-experiment/run.js -->
~~~js
function inspectEval() {
  eval("var evalBinding = 1");
  console.log(typeof evalBinding);
}
inspectEval();
~~~

Expected output

~~~text
undefined
~~~

> **Common misconception** The call stack is not the heap. The stack tracks active execution. Objects can outlive the calls that created them when reachable elsewhere.

> **Interview Question** What creates a function execution context? **Model answer** Calling a function creates a context with its own parameters and local bindings. The call stack records that it is active.

> **Interview Question** Does hoisting move code? **Model answer** No. Declaration instantiation establishes bindings and initial states before statements execute.

> **Interview Question** What happens on stack overflow? **Model answer** Too many nested calls exhaust the implementation's call-stack capacity. Node throws a RangeError rather than keeping unbounded call frames.

### Task: draw a call stack

Add a helper function called from two nested functions. Draw the stack immediately before the helper returns and state which context resumes. Requirements: include the global/module frame and one local per active function. Hint: calls push, returns pop. Difficulty: Easy. Reference: [Chapter 02 tasks](../../solutions/ch02/tasks/stack-trace.md).

## Lexical environments and the scope chain

A lexical environment maps identifier names to bindings and points to an outer environment. When code reads a name, the engine checks the current environment. If it is absent, it follows the outer link until it finds the binding or reaches the outermost environment. A nested block can create a new environment. A function's outer link is determined by where the function was defined, not where it was called.

~~~text
block environment: plan = "block"
        │ outer
function environment: plan = "function"
        │ outer
module environment: plan = "module"
        │ host/global environment
~~~

### Predict the output 1

<!-- source-file: solutions/ch02/examples/scope-1/run.js -->
~~~js
const stage = "module";
function show() {
  const stage = "function";
  { const stage = "block"; console.log(stage); }
  console.log(stage);
}
show();
console.log(stage);
~~~

<details><summary>Answer and reasoning</summary>

The output is block, function, module. The block's binding shadows the function binding inside that block only. After the block ends, lookup finds the function binding. At module level, lookup finds the module binding.
</details>

### Predict the output 2

<!-- source-file: solutions/ch02/examples/scope-2/run.js -->
~~~js
const label = "outer";
function report() { console.log(label); }
function callFromHere() {
  const label = "caller";
  report();
}
callFromHere();
~~~

<details><summary>Answer and reasoning</summary>

The output is outer. report was created in the module environment, so its outer link points there. The caller's local label does not affect lexical lookup.
</details>

### Predict the output 3

<!-- source-file: solutions/ch02/examples/scope-3/run.js -->
~~~js
Function("accidentalScopeName = 4")();
console.log(globalThis.accidentalScopeName);
delete globalThis.accidentalScopeName;
try { Function("'use strict'; strictScopeName = 5")(); }
catch (error) { console.log(error.name); }
~~~

<details><summary>Answer and reasoning</summary>

The output is 4 and ReferenceError. A Function body without a strict directive is sloppy code, so assigning to an unresolvable name creates a global property. Strict code rejects that assignment. The example deletes its demonstration property immediately.
</details>

Global, function, block, and module scope describe different binding regions. Top-level ESM declarations belong to the module environment and do not become properties of globalThis. ESM is always strict. A classic script may be sloppy unless it starts with a strict directive. Function constructors and ordinary scripts have their own mode rules.

<!-- source-file: solutions/ch02/examples/module-scope/run.js -->
~~~js
const moduleOnlyName = "receipt";
console.log(Object.hasOwn(globalThis, "moduleOnlyName"));
~~~

Expected output

~~~text
false
~~~

> **Common misconception** A function does not inherit local names from its caller. Lexical scope follows the definition site.

> **Common misconception** A top-level module const is not the same as a property on globalThis.

> **Interview Question** What is the scope chain? **Model answer** It is the chain of lexical environments followed when resolving an identifier from the current scope outward.

> **Interview Question** What is shadowing? **Model answer** A closer environment contains a binding with the same name as an outer binding, so lookup selects the closer binding.

> **Interview Question** How does strict mode change an accidental assignment? **Model answer** It throws a ReferenceError when assignment targets an unresolvable name, rather than creating a global property.

### Task: locate the binding

For each read in task code, draw the environment that provides the selected name. Include a block shadow and a function that calls another function. Hint: the call site does not create the callee's outer link. Difficulty: Medium. Reference: [Chapter 02 tasks](../../solutions/ch02/tasks/scope-chain.md).

## Hoisting, TDZ, and loop bindings

var is scoped to the nearest function or script, not a block. Its binding is initialized to undefined at declaration instantiation. A function declaration is initialized with its function value. A var-bound function expression only has a var binding before its assignment runs. let and const bindings are created at block entry but uninitialized until their declaration executes. Reading them earlier throws ReferenceError. This interval is the Temporal Dead Zone. typeof does not avoid the error for a lexical binding in its TDZ. A class declaration also has a TDZ.

Loop let creates a distinct binding for each iteration when the loop body closes over it. var reuses one binding across the loop. The closure reads that shared binding later and therefore observes the final value.

~~~text
var: binding exists as undefined ───── assignment executes
let/const/class: uninitialized TDZ ─── declaration executes and initializes
for (let i ...): iteration 0 binding, iteration 1 binding, iteration 2 binding
for (var i ...): one shared binding
~~~

### Predict the output 1

<!-- source-file: solutions/ch02/examples/hoist-1/run.js -->
~~~js
console.log(price);
var price = 8;
console.log(price);
~~~

<details><summary>Answer and reasoning</summary>

The output is undefined and 8. The binding exists and is initialized before the first statement. The assignment still occurs only where written.
</details>

### Predict the output 2

<!-- source-file: solutions/ch02/examples/hoist-2/run.js -->
~~~js
try { console.log(typeof rate); }
catch (error) { console.log(error.name); }
let rate = 0.03;
~~~

<details><summary>Answer and reasoning</summary>

The output is ReferenceError. The name resolves to the later lexical binding, but it has not been initialized. typeof only returns "undefined" for an unresolvable name, not a binding inside the TDZ.
</details>

### Predict the output 3

<!-- source-file: solutions/ch02/examples/hoist-3/run.js -->
~~~js
const oldCallbacks = [];
for (var i = 0; i < 3; i++) oldCallbacks.push(() => i);
const newCallbacks = [];
for (let j = 0; j < 3; j++) newCallbacks.push(() => j);
console.log(oldCallbacks.map((read) => read()).join(","));
console.log(newCallbacks.map((read) => read()).join(","));
~~~

<details><summary>Answer and reasoning</summary>

The output is 3,3,3 and 0,1,2. Each var closure retains access to the same function-scoped i, whose final value is 3. Each let iteration has its own binding, so the closures return their iteration values.
</details>

This runnable experiment combines declaration forms. It calls a hoisted function declaration, then observes that a var-bound function expression is undefined before assignment. Classes and lexical declarations stay in their TDZ until initialization.

<!-- source-file: solutions/ch02/examples/hoist-experiment/run.js -->
~~~js
if (true) { var blockValue = 3; let blockOnly = 4; }
console.log(blockValue, typeof blockOnly);
const cart = { count: 1 };
cart.count = 2;
console.log(cart.count);
console.log(typeof laterExpression);
var laterExpression = function namedExpression() {};
function laterDeclaration() { return "ready"; }
console.log(laterDeclaration());
try { new ExampleReceipt(); }
catch (error) { console.log(error.name); }
class ExampleReceipt {}
console.log(typeof ExampleReceipt);
~~~

Expected output

~~~text
3 undefined
2
undefined
ready
ReferenceError
function
~~~

The complete experiment also shows const protecting a binding while its object can still change, plus declaration versus expression behavior.

> **Common misconception** Function declarations, function expressions, var, and let are not all hoisted in the same way. Their bindings have different creation and initialization behavior.

> **Common misconception** typeof is not safe for every undeclared-looking name. A lexical binding in the TDZ still throws.

> **Interview Question** Why does let repair the loop callback bug? **Model answer** A per-iteration lexical binding is created, so each closure retains the binding for its iteration instead of sharing one var binding.

> **Interview Question** Does const make an object immutable? **Model answer** No. It prevents rebinding the variable. Object properties remain mutable unless separately protected.

> **Interview Question** What is the TDZ for? **Model answer** It prevents use of a lexical binding before its declaration initializes it, making declaration order visible and avoiding an implicit undefined state.

### Task: bug museum

Diagnose the provided var-loop, TDZ, and function-expression examples. State the binding creation state and the exact point each value becomes usable. Hint: write a timeline with declaration instantiation before source execution. Difficulty: Hard. Reference: [Chapter 02 bug museum](../../solutions/ch02/tasks/bug-museum.md).

## Chapter project: Shopping cart and pricing calculator

### Goals and functional requirements

1. Add a product with a name, integer price in cents, and quantity.
2. Compute total cents without floating point.
3. Return a snapshot so callers cannot mutate internal cart state accidentally.
4. Include separate bug museum files showing var-loop output and a real TDZ error.

Non-functional requirements: pure pricing functions where possible, explicit validation, node:test coverage, deterministic output, and no third-party dependencies.

### File tree and file responsibilities

~~~text
ch02-shopping-cart/
├── package.json
├── README.md
├── src/cart.js
├── src/cli.js
├── bugs/var-loop.bug.js
├── bugs/tdz.fail.js
└── test/cart.test.js
~~~

- package.json defines ESM, scripts, and Node engine. It must not hide intentional failure files in normal tests.
- README.md documents use and bug museum instructions. It must not contain duplicate cart logic.
- src/cart.js exports createCart() and priceItems(items). It validates integer minor units and quantities. It must not read process arguments.
- src/cli.js exports main(argv). It wires an example cart and output. It must not contain reusable pricing rules.
- bugs/var-loop.bug.js demonstrates shared var binding with successful but surprising output. It must not be included in the normal build.
- bugs/tdz.fail.js intentionally reads a lexical binding before initialization. It must not be imported by the application.
- test/cart.test.js checks totals, snapshots, and invalid values. It must not depend on external services.

### Build guide and acceptance

1. Define and validate the item shape.
2. Keep the cart's internal array private inside a closure.
3. Copy item data when adding and when returning a snapshot.
4. Sum integer cents and reject invalid counts/prices.
5. Add tests and run the failure check for the isolated TDZ file.

Acceptance: npm test passes; node src/cli.js prints a deterministic integer-cent total; the var bug prints repeated final values; the TDZ file exits with ReferenceError. Stretch goals: support removal by SKU; add discount rules represented in basis points; add a bounded maximum line count. Reference: [solutions/ch02/project](../../solutions/ch02/project/README.md).

## Recap

- Execution contexts track active work; function calls push and returns pop.
- Bindings are established before statement execution, but not all bindings are initialized alike.
- Lexical lookup follows the definition site's outer environment chain.
- Blocks and modules have lexical scope; top-level ESM declarations do not pollute globalThis.
- var is initialized to undefined, while let/const/class are in a TDZ until initialization.
- A per-iteration let binding gives each closure its own loop value.

## Self-check quiz

1. Predict the output of the first context puzzle.
2. Which environment does a function use to find an outer variable?
3. What does typeof do with a lexical binding in the TDZ?
4. Why do closures in a var loop observe the final index?
5. Which declaration creates a binding initialized to undefined before its assignment?

<details><summary>Answers</summary>

1. A, C, B because the function context runs before the caller resumes.
2. The lexical environment chain based on where the function was defined.
3. It throws ReferenceError because the binding exists but is uninitialized.
4. They all close over one shared var binding.
5. var.
</details>

## Further reading

- [MDN: Hoisting](https://developer.mozilla.org/en-US/docs/Glossary/Hoisting)
- [MDN: Closures](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Closures)
- [ECMAScript specification](https://tc39.es/ecma262/) — search GlobalDeclarationInstantiation, FunctionDeclarationInstantiation, and ResolveBinding.
- [javascript.info: Variables](https://javascript.info/variables)
- [Node.js ECMAScript modules](https://nodejs.org/api/esm.html)
