# Chapter 11 project: fully tested rate-limit library

## Overview and learning goals

Build a small in-memory fixed-window limiter with deterministic time. Use node:test assertions, test isolation, boundary tests, fake timers, and explicit time injection.

## Functional requirements

1. Create a limiter from a positive integer request limit and positive window duration.
2. Track counts independently per string key.
3. Allow at most the configured number of requests before the window expires.
4. Start a new window when now is greater than or equal to start plus duration.
5. Provide clear(key) and return whether a bucket existed.
6. Reject invalid configuration with RangeError.

## Non-functional requirements

The library is deterministic under an injected clock, has no I/O, and stores only active keys. Tests use isolated state and do not wait for real timers. No third-party runtime dependency is allowed.

## File structure

```text
project/
├── package.json
├── README.md
├── src/
│   └── rate-limit.js
└── test/
    └── rate-limit.test.js
```

## File-by-file description

- package.json: ESM engine and test, lint, format, build scripts. It must not contain limiter logic.
- README.md: project contract, tree, milestones, and acceptance steps. It must not contain the full implementation.
- src/rate-limit.js: exports createFixedWindowLimiter({ limit, windowMs, now }): { take(key): boolean; clear(key): boolean }. It must not read global time except through the default injected function and must not start timers or perform I/O.
- test/rate-limit.test.js: tests configuration, independent keys, exact reset boundary, clearing, and fake timer behavior. It must not sleep against wall-clock time.

## Step-by-step build guide

1. Validate limit and windowMs before allocating state.
2. Store each bucket's starting timestamp and accepted count in a Map.
3. Check the expiry boundary before checking capacity.
4. Inject a clock to make business-time tests deterministic.
5. Add tests for before, at, and after the exact boundary.
6. Use node:test mock timers for code that truly depends on timer scheduling.

## Acceptance criteria

```bash
npm test
npm run lint
npm run format:check
npm run build
```

All three tests pass. The test suite contains no skipped tests and does not depend on real elapsed time.

## Stretch goals

- Add a sliding-window implementation and compare memory cost.
- Add a bounded key eviction policy.
- Add a token-bucket policy with property-style tests.
