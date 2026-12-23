# Chapter 14 project: typed event bus

## Overview and learning goals

Build a generic event bus whose event keys determine payload types. Practice generic classes, key constraints, indexed access types, callbacks, private state, and unsubscribe functions.

## Functional requirements

1. Accept a generic event map whose keys map to payload types.
2. Type on(event, listener) so the listener receives that event's payload only.
3. Type emit(event, payload) so the payload matches the selected event key.
4. Permit multiple listeners per event and invoke them in registration order.
5. Return an unsubscribe function from on.
6. Do nothing when an event has no listeners.

## Non-functional requirements

Use strict TypeScript and preserve the event-to-payload relation at the public API. Keep the implementation in-memory and dependency-free. Listener removal must not retain subscriptions after unsubscribe.

## File structure

```text
project/
├── package.json
├── README.md
├── tsconfig.json
├── src/
│   └── event-bus.ts
└── test/
    └── event-bus.test.ts
```

## File-by-file description

- package.json: typecheck, Vitest, lint, format, and build commands. It must not contain event dispatch logic.
- README.md: this specification, file map, milestones, and acceptance checks. It must not include a full implementation.
- tsconfig.json: strict NodeNext config with exact optional properties, unchecked index protection, and verbatim module syntax. It must exclude output.
- src/event-bus.ts: exports EventMap and EventBus<Events>. Public signatures are on<Key extends keyof Events>(event: Key, listener: (payload: Events[Key]) => void): () => void and emit<Key extends keyof Events>(event: Key, payload: Events[Key]): void. It must not use any or perform I/O.
- test/event-bus.test.ts: tests payload delivery, ordering, and unsubscribe behavior. It must not rely on timers or network access.

## Step-by-step build guide

1. Constrain the generic to a string-keyed event payload map.
2. Use keyof Events to restrict public event names.
3. Use Events[Key] to relate the selected key to its payload.
4. Store listener sets internally and return a closure that removes one listener.
5. Test that the correct payload is delivered and an unsubscribed callback stops receiving events.
6. Add a compile-time check that an invalid key or payload is rejected.

## Acceptance criteria

```bash
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All checks pass and tests prove subscription cleanup.

## Stretch goals

- Add once(event, listener) with automatic cleanup.
- Add a typed asynchronous event queue with bounded capacity.
- Add type tests for invalid event names and mismatched payloads.
