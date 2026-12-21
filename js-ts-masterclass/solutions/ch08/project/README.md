# Event-loop visualizer

## Overview and learning goals

Create a small Node tracer that records synchronous steps, promise jobs, queueMicrotask jobs, an I/O callback, an immediate, and a timer. The goal is to connect observed ordering to the runtime phase model without treating unspecified timing as a promise.

## Functional requirements

1. Record synchronous start and end before microtask callbacks.
2. Demonstrate insertion order for a promise reaction and queueMicrotask.
3. Schedule setImmediate and setTimeout from a filesystem I/O callback.
4. Print one event per line in a deterministic order on the pinned Node release.
5. Export reusable trace functions for tests.

## Non-functional requirements

Use Node built-ins only. Do not use arbitrary sleeps to mask a race. Tests must assert event order and complete without external services.

## File structure

```text
project/
├── README.md
├── package.json
├── src/
│   ├── cli.js
│   └── trace.js
└── test/
    └── trace.test.js
```

## File-by-file description

| File               | Responsibility and exports                                                                                        | Must not contain                |
| ------------------ | ----------------------------------------------------------------------------------------------------------------- | ------------------------------- |
| package.json       | ESM metadata and start, test, lint, format:check, build commands                                                  | Scheduling implementation       |
| README.md          | Requirements, signatures, milestones, and acceptance criteria                                                     | Reference implementation bodies |
| src/trace.js       | Exports traceMicrotasks(): Promise<string[]>, traceIoPhases(): Promise<string[]>, buildTrace(): Promise<string[]> | CLI argument parsing            |
| src/cli.js         | Calls buildTrace and prints one label per line                                                                    | Event-loop scheduling internals |
| test/trace.test.js | Asserts microtask and I/O phase ordering                                                                          | Production-only behavior        |

## Step-by-step build guide

1. Create a trace array and record the synchronous start event.
2. Queue one promise reaction and one queueMicrotask callback.
3. Record synchronous completion, then yield through setImmediate so queued jobs can finish.
4. Start a filesystem read and schedule a timer and immediate from its callback.
5. Resolve after both callbacks append a label. Assert the pinned runtime ordering.
6. Compose the traces and print each label with a CLI.

## Acceptance criteria

Run npm test, npm run lint, npm run format:check, and npm run build. Three tests must pass. npm start prints stack:start, stack:end, microtask:promise, microtask:queueMicrotask, io:immediate, and io:timer on separate lines.

## Stretch goals

- Add a visualization of which statements execute synchronously and which are queued.
- Add a bounded starvation demo that completes after a configured job count.
- Compare top-level ESM, CommonJS entry, and an async continuation in a separate report.
