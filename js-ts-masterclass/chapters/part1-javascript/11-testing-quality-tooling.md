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
- Choose between node:test, Vitest, and Jest from project constraints.
- Distinguish stub, spy, fake, and mock, and mock boundaries rather than internals.
- Recognize coverage traps and configure lint, format, and CI quality gates.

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

## Choosing a test runner: node:test, Vitest, or Jest

The runner is infrastructure, and infrastructure choices should come from constraints, not popularity.

| Question | node:test | Vitest | Jest |
|---|---|---|---|
| Extra dependency | None, ships with Node | Yes | Yes |
| TypeScript source | Loader or build step on older Node | Transpiles through Vite tooling | Needs a transform such as ts-jest or SWC |
| Mocking API | `context.mock` functions, methods, timers | `vi.fn`, `vi.mock`, fake timers | `jest.fn`, `jest.mock`, fake timers |
| DOM environment | Not built in | jsdom or happy-dom options | jsdom environment |
| Coverage | Built-in V8 coverage flag | V8 or Istanbul provider | Istanbul by default |

Choose node:test when the code is plain JavaScript or already compiled, minimizing dependencies matters, and the team is comfortable with `node:assert/strict`. That is why this chapter and the rate limiter project use it: the behavior under test is pure logic, and a framework would add configuration without adding evidence. Choose Vitest when the project already uses Vite, tests import TypeScript source directly all day, or its mocking ergonomics save real time. Choose Jest when maintaining an existing Jest suite or when a needed library assumes Jest globals and matchers.

Migrating a working suite between runners rarely finds bugs; it mostly rewrites imports, mock calls, and timer APIs. Spend that effort on missing boundary tests. The reverse mistake is refusing a needed runner, then hand-building watch mode and coverage merging. Name the capability you need and let that answer decide.

> **Common misconception** A bigger test framework produces better tests. The runner executes tests; it does not decide whether the assertions prove anything.

## Mocking in depth: stub, spy, fake, and mock

These words are often used interchangeably, but they describe different jobs. A stub returns configured values so the code under test can proceed. A spy records how it was called. A fake is a working lightweight implementation, such as an in-memory repository backed by a `Map`. A mock in the strict sense also carries expectations about calls and verifies them. In everyday Node code the practical question is simpler: which boundary are you replacing, and what will the test assert afterward?

Prefer replacing a boundary you own, such as a clock, a sleep function, a repository port, or an HTTP client interface. That keeps the test stable when internal helpers are renamed. Mocking an internal helper, or the very function being tested, proves only that the mock was configured correctly, and module mocking couples tests to file layout so a harmless refactor breaks them.

The test context provides function mocks without another dependency. `context.mock.fn(implementation)` wraps a function and records each call, including arguments, on `mock.calls`, so a test can assert `notify.mock.calls.length` and `notify.mock.calls[0].arguments`. `context.mock.method(object, "name", replacement)` temporarily replaces a method on an existing object and restores it when the test context finishes. It suits a collaborator you cannot inject, but each use hints that the design may be hiding a dependency. A constructor parameter or function argument makes the same replacement explicit in the signature.

The retry task from earlier in this chapter shows injection in full. Nothing waits, and the delay policy itself becomes assertable data:

```js
import assert from "node:assert/strict";
import test from "node:test";

async function retry(operation, { attempts, sleep }) {
  let lastError;
  for (let attempt = 1; attempt <= attempts; attempt += 1) {
    try {
      return await operation(attempt);
    } catch (error) {
      lastError = error;
      if (attempt < attempts) await sleep(attempt * 100);
    }
  }
  throw lastError;
}

test("retry succeeds on the third attempt without real waiting", async () => {
  const delays = [];
  const result = await retry(
    async (attempt) => {
      if (attempt < 3) throw new Error("transient");
      return "ok";
    },
    { attempts: 3, sleep: async (ms) => delays.push(ms) },
  );
  assert.equal(result, "ok");
  assert.deepEqual(delays, [100, 200]);
});

test("retry rethrows the last error after the final attempt", async () => {
  await assert.rejects(
    retry(async () => { throw new Error("still down"); },
      { attempts: 2, sleep: async () => undefined }),
    /still down/,
  );
});
```

Expected result: both tests pass immediately, with no real delay. The success test proves the value and the backoff sequence. The failure test proves the error is not swallowed, which is the branch teams most often forget.

Common mocking mistakes follow a pattern. Asserting only that a mock was called, without asserting the outcome, lets a broken result pass. Configuring a stub to return the exact value the implementation should compute copies the implementation into the test. Sharing one mock across tests leaks call history and makes assertions depend on execution order. A stub that always resolves hides the rejection path entirely.

> **Warning** A stub that never fails, never returns empty, and never returns a boundary value trains the suite to expect a friendlier world than production provides. Configure doubles for the failure and empty cases too.

> **Interview Question** What is the difference between a fake and a stub? **Model answer** A stub returns configured answers for specific calls. A fake is a simplified working implementation, such as an in-memory repository, that behaves consistently across many calls.

### Task: replace a method mock with injection

Find or write a function that reads `Date.now()` directly and is tested by stubbing the global. Refactor it to accept a `now` parameter defaulting to `Date.now`, then rewrite the test without any global stub. Requirements: production callers keep working unchanged. Difficulty: Medium.

## Table-driven tests and assertion discipline

Many bugs live in a table of inputs: empty, one, limit minus one, limit, limit plus one, negative, invalid type. Copying one test per row invites drift, where rows quietly stop asserting the same thing. A loop over named cases keeps the assertion in one place while each case still reports separately.

```js
import assert from "node:assert/strict";
import test from "node:test";

function classifyQuota(used, limit) {
  if (!Number.isInteger(used) || used < 0) throw new RangeError("used");
  if (used < limit) return "available";
  if (used === limit) return "exhausted";
  return "over";
}

const cases = [
  { name: "empty quota is available", used: 0, limit: 3, expected: "available" },
  { name: "one below the limit is available", used: 2, limit: 3, expected: "available" },
  { name: "exactly at the limit is exhausted", used: 3, limit: 3, expected: "exhausted" },
  { name: "above the limit is over", used: 4, limit: 3, expected: "over" },
];

for (const { name, used, limit, expected } of cases) {
  test(name, () => {
    assert.equal(classifyQuota(used, limit), expected);
  });
}

test("negative usage is rejected", () => {
  assert.throws(() => classifyQuota(-1, 3), RangeError);
});
```

Why it works this way: case names state the rule, so a failure reads like a broken requirement rather than a broken line number. The boundary rows catch off-by-one errors; a table of only comfortable middle values would pass even with the wrong comparison operator.

Assertion choice matters as much as case choice. Prefer exact assertions from `node:assert/strict`, assert an error type or code rather than message wording unless the message is contractual, and avoid `assert.ok(result)` when the expected value is known. A snapshot reviewers blindly update records current behavior; it does not check correct behavior.

## Coverage traps and what to measure instead

Coverage answers one narrow question: which lines, branches, or functions executed during the suite? Node can report it and enforce thresholds directly:

```bash
node --experimental-test-coverage --test
node --experimental-test-coverage --test-coverage-lines=90 --test-coverage-branches=80 --test
```

Before setting such a gate, understand how it can be satisfied without improving the suite. A test can call a function and assert nothing, executing every line while checking no result. Line coverage can reach 100 percent while a condition is only ever true, because the untaken side may not be a separate line. Branch coverage is stricter and usually more informative for business rules. Function coverage mainly finds dead code.

Consider a discount where `price >= 100` earns a reduction. Tests at price 150 and price 50 give full line and branch coverage, yet neither checks exactly 100, where a `>` instead of `>=` bug would hide. Coverage cannot see the missing input because the input space is not part of the report. That is the central trap: coverage measures code exercised, not requirements verified.

Mutation testing attacks the gap from the other side: a tool deliberately changes operators and constants, then checks whether the suite fails. A surviving mutant, such as `>=` changed to `>` with no failing test, points at a missing boundary assertion. Mutation runs are slower, so run them on critical modules or on a schedule.

Use coverage as a map. Look first for uncovered branches in code handling money, permissions, retries, or errors, and add behavior assertions there. Treat a coverage drop on a change as a prompt to ask which new path lacks a test. If a threshold exists, set it as a ratchet near the current level so it prevents backsliding without demanding an arbitrary round number. Exclude generated and type-only files, because counting them rewards or punishes the team for code nobody wrote.

> **Interview Question** A module has 100 percent line coverage and still shipped a boundary bug. How? **Model answer** The lines executed, but no test used the exact boundary input or asserted the boundary result. Coverage records execution, not input completeness or assertion quality.

### Task: break your own coverage

Take the rate limiter project, delete the assertion that checks rejection at the limit, and run coverage. Record which percentages change and which do not. Then restore the assertion and write one sentence on what the experiment proves. Difficulty: Medium.

## Lint, format, and CI quality gates

ESLint and Prettier divide the work: ESLint analyzes code for suspicious patterns such as unused variables or accidental globals, while Prettier rewrites layout such as indentation, quotes, and line breaks. Formatting rules inside a linter create noisy conflicts, and a formatter cannot detect a logic smell. Modern ESLint uses a flat `eslint.config.js` that composes recommended rules with file patterns, language options, and project rules such as `eqeqeq`. Prettier needs little configuration, and every option added is a future argument; a small `.prettierrc.json` recording the team's actual choices is enough.

Wire both into `package.json` scripts so local runs and CI run identical commands. Check variants must not modify files, because CI should report a problem, not silently fix and discard the fix:

```json
{
  "scripts": {
    "test": "node --test",
    "lint": "eslint src test",
    "format": "prettier --write src test",
    "format:check": "prettier --check src test",
    "check": "npm run format:check && npm run lint && npm test"
  }
}
```

A CI workflow then runs the same gate on every push and pull request, pinning the Node version and installing from the lockfile:

```yaml
name: quality
on: [push, pull_request]
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: 22, cache: npm }
      - run: npm ci
      - run: npm run format:check
      - run: npm run lint
      - run: npm test
```

Order the gate from fastest to slowest: formatting, linting, and type checking catch review noise in seconds, then tests provide the behavioral evidence. A twenty-minute pull request gate teaches developers to push and walk away, so move slow suites, such as full end-to-end or mutation runs, to a merge or nightly stage with clear ownership.

Common gate mistakes are predictable. Running the formatter in write mode in CI passes while the repository stays unformatted. Letting warnings accumulate turns the linter into decoration; fix them, downgrade rules the team does not believe in, or fail on them from the start. Installing with `npm install` instead of `npm ci` lets versions drift from the lockfile. Testing on a different Node major version than production hides runtime differences. A gate nobody can run locally with one command will be bypassed under deadline pressure.

> **Interview Question** Why run format check and lint as separate steps instead of one tool? **Model answer** They answer different questions. The formatter owns layout, the linter owns suspicious patterns. Separating them prevents rule conflicts and keeps failure messages meaningful.

## Flaky tests: diagnosis before reruns

A flaky test passes and fails on the same code. Rerunning until green trains the team to ignore red builds, including the real one. Diagnose by category: order dependence (shared mutable state or a mock never reset), time dependence (real clocks, timers, time zones), concurrency dependence (parallel tests competing for a port, file path, or fixed key), and external dependence (a network service you do not control). Run the suspect alone, then with its neighbors, to confirm order dependence.

Fixes match the categories: fresh state per test, injected clocks and seeded randomness, unique temporary directories and ephemeral ports, and fakes at external boundaries. If a flaky test cannot be fixed immediately, quarantine it with an owner and an expiry date, and keep it running in a non-blocking job so its signal is not lost.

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

## Extended self-check

1. When does a project outgrow node:test?
2. Why assert a public result before asserting a mock call?
3. How can branch coverage be complete while a boundary bug survives?
4. Why must CI run the formatter in check mode rather than write mode?

<details><summary>Answers</summary>

1. When it needs a capability the built-in runner lacks, such as a DOM environment or mature module mocking for a large TypeScript suite.
2. The result is the contract. A call assertion alone can pass while the returned value is wrong.
3. Both branches executed, but no test used the exact boundary input or asserted its result.
4. Write mode fixes files inside CI and discards the fix, so the repository stays unformatted while the gate passes.

</details>

## Further reading

- [Node.js test runner](https://nodejs.org/api/test.html), especially test context, hooks, mocks, and coverage.
- [Node.js assertions](https://nodejs.org/api/assert.html) and [Node.js CLI test options](https://nodejs.org/api/cli.html#test-runner-execution-model).
- [ESLint](https://eslint.org/docs/latest/) for flat configuration and rules.
- [Prettier](https://prettier.io/docs/) for formatting configuration.
- [JSDoc](https://www.typescriptlang.org/docs/handbook/jsdoc-supported-types.html) and TypeScript's JavaScript checking guide.
- [javascript.info: automated testing](https://javascript.info/testing-mocha) for general test design ideas; the examples in this course use node:test rather than Mocha.
