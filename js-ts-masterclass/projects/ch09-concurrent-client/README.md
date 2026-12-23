# Chapter 09: Concurrent payment lookup client

## Overview and learning goals

A support dashboard needs ordered payment details, but the upstream service limits simultaneous reads. Build three composable functions: a bounded mapper, a retry policy and a JSON GET client. Use Chapter 03 closures for shared progress, Chapter 07 error handling for cleanup and Chapter 08 scheduling to test the policy without a stopwatch.

## Functional requirements

1. `mapConcurrent(items, limit, worker, signal?)` takes a stable array. Run at most `limit` calls to `worker(item, index, signal)` at once. Return a promise for the ordered results, including `[]` for an empty batch. Reject a nonpositive or noninteger limit with `RangeError`.
2. Stop claiming new work once a failure is observed and reject the batch. Calls already started may finish. Check cancellation before work and after each awaited call. Pass the caller's signal to the worker.
3. `retry(operation, options?)` calls `operation(attempt, signal)` starting at 1. The total `attempts` defaults to 3 and must be a positive safe integer. A synchronous `shouldRetry(error)` defaults to true. On exhaustion or a permanent failure, throw the original last error. Never retry after cancellation.
4. Between eligible attempts only, await `sleep(ms, signal)` (default: abortable Node timer). Start at `delayMs` (default 100, integer 0 to 30000), double up to 30000 ms. Reject invalid retry settings with `RangeError`.
5. `getJson(url, options?)` calls `fetchImpl(url, { method: "GET", signal })` (default: built-in `fetch`). Return the parsed JSON on success. Cancel unused error bodies, report `HTTP <status>`, and retry only 502, 503 and 504 using the retry settings above. Propagate transport errors, other statuses and malformed JSON without retrying.
6. Use one `timeoutMs` budget per URL, including retries, waits and body consumption. Default to 5000; reject values outside the integer range 1 to 2147483647 with `RangeError`. Abort with `TimeoutError` or the caller's earlier abort reason. Clear the timer on every exit. Injected operations must honor the signal.
7. Run the client on local JSON data URLs for `pay-1`, `pay-2`, `pay-3` with limit 2. Print the returned IDs in uppercase, one per line.

## Non-functional requirements

Use ESM and Node built-ins only. No network calls, real sleeps or elapsed-time assertions in tests. Keep the library silent; the CLI owns output. Never log payloads or credentials. Memory for result slots may scale with input length but pending worker loops must scale with the limit. This is a read-only client, not a retry policy for transfers.

## File structure

```text
project/
├── README.md
├── package.json
├── src/
│   ├── cli.js
│   └── client.js
└── test/
    └── client.test.js
```

## File-by-file description

| File                  | Responsibility and exports                                                                                   | Must not contain                          |
| --------------------- | ------------------------------------------------------------------------------------------------------------ | ----------------------------------------- |
| `package.json`        | Private ESM workspace, Node engine and `start`, `test`, `lint`, `format:check`, `build` scripts. No exports. | Runtime dependencies or policy code       |
| `README.md`           | Document usage, failure policy and commands. No exports.                                                     | Implementation bodies                     |
| `src/client.js`       | Export the three async functions above. Keep the HTTP status error type private.                             | Console output, fixed URLs or CLI startup |
| `src/cli.js`          | Compose `mapConcurrent` and `getJson` using local fixtures. No exports.                                      | Retry logic or external requests          |
| `test/client.test.js` | Register `node:test` cases with controlled promises, fake responses and a mock clock. No exports.            | Live endpoints or timing guesses          |

Root ESLint and Prettier config applies. Fixtures are inline. Part I uses JavaScript, so there is no project `tsconfig.json`. The reference workspace additionally runs the four sibling chapter exercises under `../tasks`.

## Step-by-step build guide

1. Sketch the batch as an array of result slots and a shared cursor. Start `min(limit, items.length)` loops. Claim a slot before the first `await`. Hold the first lookup with `Promise.withResolvers()` while the second worker processes two items.
2. Add the stop flag and signal checks. Test failure with a sibling already pending. Resolve that sibling and verify that the third item never starts.
3. Implement `retry` independently. Inject a sleep function that records delays. Three failed attempts with base 12 should record `[12, 24]` and propagate the third error.
4. Implement the GET adapter. Check `response.ok` before decoding. Use fake `Response` instances to exercise both branches, and classify only errors created by the HTTP adapter.
5. Create the deadline outside the retry loop. Combine its signal with caller cancellation using `AbortSignal.any`. Keep `return await` inside the cleanup boundary. Use `t.mock.timers` to advance seven of ten milliseconds before a pending body read, then expire the remaining three.
6. Connect the CLI. Use `JSON.stringify` and `encodeURIComponent` for the data URL payload. Check that only the CLI prints.

## Acceptance criteria

From the [reference workspace](../../solutions/ch09/project/) run:

```bash
npm test
npm run lint
npm run format:check
npm run build
npm start --silent
```

All exit zero. Require coverage of reordered completion and peak concurrency, empty batches, invalid arguments, sibling failure, cancellation before and during work, retry success and exhaustion, capped delays, response disposal, permanent errors, a shared deadline and timer cleanup. The reference has 12 project tests plus 4 task tests. Lint and syntax checks report no errors; Prettier reports no differences. The CLI prints:

```text
PAY-1
PAY-2
PAY-3
```

## Stretch goals

- Add jitter with an injected random source and assert its bounds.
- Give the whole batch a separate cancellation budget.
- Add a circuit breaker around repeated remote failures.
