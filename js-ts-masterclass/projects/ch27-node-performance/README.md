# Chapter 27 project: diagnose a slow Node service

## Overview and learning goals

Build a small diagnostics library that reports event-loop delay/utilization, computes percentiles safely, and moves CPU work off the main JavaScript thread. Practice measuring before tuning and distinguish the libuv I/O pool from worker_threads.

## Functional requirements

1. nearestRank accepts finite sample arrays and a percentile in (0, 1].
2. observeEventLoop uses monitorEventLoopDelay and eventLoopUtilization, with a method to stop its histogram.
3. sumInWorker runs CPU work in a worker thread and validates the returned message.
4. The demo prints worker result 50005000.

## Non-functional requirements

Keep metrics units explicit, never assert that one noisy wall-clock measurement is a benchmark, reject invalid input, and ensure worker errors reject the returned promise.

## File structure

```text
ch27-node-performance/
├── package.json
├── tsconfig.json
├── README.md
├── src/
│   ├── cpu-worker.ts
│   ├── main.ts
│   ├── metrics.ts
│   └── worker.ts
└── test/
    └── metrics.test.js
```

## File-by-file description

| File                 | Responsibility, signatures, and boundary                                  | Must not contain                                     |
| -------------------- | ------------------------------------------------------------------------- | ---------------------------------------------------- |
| package.json         | ESM and typecheck/test/lint/format/build/start scripts                    | profiling results claimed as universal               |
| tsconfig.json        | strict NodeNext project config                                            | generated output or runtime settings                 |
| README.md            | spec, milestones, commands                                                | implementation bodies                                |
| src/metrics.ts       | nearestRank(values, percentile), observeEventLoop(interval), sumTo(limit) | CPU work on behalf of the worker API                 |
| src/cpu-worker.ts    | worker entry; receives a number and posts sumTo result                    | application-server logic                             |
| src/worker.ts        | sumInWorker(limit): Promise<number>                                       | assuming worker messages are trusted without a check |
| src/main.ts          | deterministic CLI demonstration                                           | reusable worker implementation                       |
| test/metrics.test.js | tests percentiles, boundaries, and real worker result                     | timing thresholds that vary by host                  |

## Step-by-step build guide

1. Implement nearest-rank selection on a sorted copy and validate its inputs.
2. Wrap monitorEventLoopDelay and eventLoopUtilization behind start/read/stop methods.
3. Add sumTo with safe integer input validation.
4. Create the worker entry and pass input through workerData.
5. Resolve only validated worker messages and reject errors or abnormal exits.
6. Profile the synchronous demo using --cpu-prof; compare a main-thread run with a worker run.
7. Use --heap-prof and a heap snapshot on an intentionally retained object; record the owner that keeps it reachable.

## Acceptance criteria

Run npm run typecheck, npm test, npm run lint, npm run format:check, npm run build, and npm start. Three Jest tests pass; npm start prints worker result 50005000. Profiling artifacts are generated only when the learner runs the documented commands and are not committed.

## Stretch goals

- Add a worker pool with a fixed size and graceful close.
- Export an event-loop lag histogram through the Chapter 20 metrics registry.
- Capture a CPU profile for a deliberately slow report and document the dominant stack.
