# 11 · Testing and Quality Tooling for JavaScript

## Overview

Tests make behavior repeatable and changes reviewable. The Node test runner is included with the runtime, so a small service can begin with no test dependency. A reliable suite controls time, randomness, I/O, and shared state instead of hoping the machine behaves the same on every run.

## Learning objectives

- Organize node:test cases with assertions, subtests, hooks, and mocks.
- Test asynchronous success, rejection, and boundary behavior deterministically.
- Use fake timers and distinguish them from injecting a clock.
- Explain coverage and why a percentage does not prove correctness.
- Configure ESLint and Prettier for different jobs.
- Add JSDoc and // @ts-check to legacy JavaScript as a bridge to TypeScript.

## Assertions, subtests, and test structure

A test should arrange known state, act once, and assert an externally visible result. Subtests give related cases a shared subject while preserving separate failure reports. Use strict assertions so values like 1 and "1" do not accidentally compare as equal.

```text
test case
  ├─ arrange fixture or fake
  ├─ act once through public behavior
  └─ assert result, state, or error
```

The project implements a limiter whose clock is injected. This runnable experiment proves that the exact window boundary starts a new bucket.

<!-- source-file: solutions/ch11/examples/rate-window/run.js -->

```js
import { createFixedWindowLimiter } from "../../project/src/rate-limit.js";

let now = 1_000;
const limiter = createFixedWindowLimiter({
  limit: 2,
  windowMs: 50,
  now: () => now,
});
console.log(
  limiter.take("org-1"),
  limiter.take("org-1"),
  limiter.take("org-1"),
);
now += 50;
console.log(limiter.take("org-1"));
```

Expected output

```text
true true false
true
```

Why it works this way: the limiter compares the current time to the bucket start plus the duration. At equality, the window is expired. Injecting now isolates the behavior from wall-clock timing, scheduler delay, and machine load.

> **Common misconception** A test that passes once is deterministic. A test that depends on a network, real clock, unseeded random value, or test order may fail later without a code change.

> **Idiomatic way** Test a boundary immediately before it, at it, and after it. Use dependency injection for time and randomness when the code has business rules involving them.

### Task: split arrange, act, and assert

Refactor a test with setup and multiple assertions into focused subtests for a new key, an allowed request, and a rejected request. Requirements: each test must start with fresh limiter state. Hint: create the limiter inside each subtest. Difficulty: Easy. Reference: [test design task](../../solutions/ch11/tasks/design.md).

## Async tests, hooks, mocks, and fake time

Node waits for a promise returned by a test callback. A rejected returned promise fails the test. Do not start asynchronous work without returning or awaiting it. Hooks are useful for shared setup such as a temporary directory, but global mutable fixtures create order dependencies. Mock a boundary such as a clock or repository, not the implementation's internal helper functions.

The Node test context provides mock timers. This assertion-based example is exercised by the project tests, where the test runner owns the output. The injected-clock experiment above is simpler for a business deadline because it controls the value being compared. Use fake timers when the behavior under test is timer scheduling itself.

```js
test("timer does not run before its due time", (context) => {
  context.mock.timers.enable({ apis: ["setTimeout"] });
  let fired = false;
  setTimeout(() => {
    fired = true;
  }, 20);
  context.mock.timers.tick(19);
  assert.equal(fired, false);
  context.mock.timers.tick(1);
  assert.equal(fired, true);
});
```

Why it works this way: a test context owns its mock timer state, and tick advances only that virtual clock. No real twenty-millisecond delay occurs. Hooks can be registered with before, after, beforeEach, and afterEach from node:test.

> **Warning** Fake timers can freeze APIs your test did not intend to replace. Keep each timer test small, and do not mix fake time with real network operations.

### Task: test a retry without sleeping

Test that an operation retries exactly twice and then succeeds. Requirements: inject a sleep function that records delays instead of waiting. Hint: treat the delay function as an ordinary collaborator. Difficulty: Medium. Reference: [async testing task](../../solutions/ch11/tasks/async.md).

## Coverage, lint, formatting, and JSDoc

Coverage shows which lines or branches executed, not whether assertions are meaningful. Use it to find untested paths, then add a behavior-focused assertion. ESLint detects suspicious or inconsistent code patterns. Prettier formats syntax consistently. Running both keeps style debates separate from correctness checks.

```js
/** @param {number[]} cents */
function totalCents(cents) {
  return cents.reduce((total, amount) => total + amount, 0);
}

console.log(totalCents([125, 75]));
```

Expected output

```text
200
```

Add // @ts-check at the top of a JavaScript file and enable checkJs in a tsconfig to ask TypeScript to check JSDoc types without rewriting the module yet.

<!-- source-file: solutions/ch11/examples/ts-check/run.js -->

```js
/** @param {number[]} cents */
function totalCents(cents) {
  return cents.reduce((total, amount) => total + amount, 0);
}

console.log(totalCents([125, 75]));
```

Expected output

```text
200
```

### Task: identify a missing branch

Run coverage on the reference project and identify an untested branch. Add one assertion that proves the branch's public effect. Requirements: do not add an assertion that merely repeats a line's implementation. Difficulty: Medium. Reference: [coverage task](../../solutions/ch11/tasks/coverage.md).

## Chapter project: tested fixed-window rate limiter

Implement the limiter described by [the project specification](../../solutions/ch11/project/README.md). It includes the complete tree, exported signature, build steps, acceptance commands, and reference implementation.

## Recap

- Test public behavior with strict assertions.
- Await asynchronous operations so failures reach the runner.
- Use fresh state and test exact time boundaries.
- Inject time for business rules and fake timers for timer behavior.
- Treat coverage as a map of exercised code, not proof of quality.
- Use ESLint for analysis and Prettier for formatting.
- JSDoc plus // @ts-check can check JavaScript before migration.

## Self-check quiz

1. Why should every asynchronous operation in a test be awaited or returned?
2. What does fake time control that a stubbed Date.now does not?
3. What does line coverage fail to tell you?
4. When should a hook be preferred to duplicated setup?
5. What does // @ts-check enable in a JavaScript file?

<details><summary>Answers</summary>

1. Otherwise the runner can finish before the operation rejects, hiding a failure.
2. It controls timer scheduling as well as the virtual time source. A stubbed clock alone does not move timers.
3. It does not show that assertions are correct or that edge cases are covered.
4. When several tests share stable setup/cleanup that is not itself the subject of each test.
5. It asks TypeScript to check the JavaScript using available inference and JSDoc annotations.

</details>

## Further reading

- [Node.js test runner](https://nodejs.org/api/test.html), especially test context, hooks, mocks, and coverage.
- [Node.js assertions](https://nodejs.org/api/assert.html) and [Node.js CLI test options](https://nodejs.org/api/cli.html#test-runner-execution-model).
- [ESLint](https://eslint.org/docs/latest/) for flat configuration and rules.
- [Prettier](https://prettier.io/docs/) for formatting configuration.
- [JSDoc](https://www.typescriptlang.org/docs/handbook/jsdoc-supported-types.html) and TypeScript's JavaScript checking guide.
- [javascript.info: automated testing](https://javascript.info/testing-mocha) for general test design ideas; the examples in this course use node:test rather than Mocha.
