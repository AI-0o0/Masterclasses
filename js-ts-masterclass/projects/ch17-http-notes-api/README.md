# Chapter 17 project: HTTP notes API

## Overview and learning goals

Build a small HTTP API first by reasoning from method, path, headers, status, and body, then use Express 5 to route and parse requests. Exercise HTTP semantics and test the app without binding a network port.

## Functional requirements

1. GET /health returns 200 and {"status":"ok"}.
2. GET /v1/notes returns an array of created notes.
3. POST /v1/notes accepts a non-blank title and returns 201, a Location header, and a note representation.
4. POST rejects malformed or blank title input with 400.
5. JSON requests use a 16 KiB body limit.
6. The app is exported as a factory so each test receives isolated memory state.

## Non-functional requirements

Use Express 5, Zod runtime validation, strict TypeScript, and supertest. Do not bind a port in unit/e2e tests. Keep transport code separate from persistence, which is introduced in a later chapter.

## File structure

```text
project/
├── package.json
├── README.md
├── tsconfig.json
├── src/
│   ├── app.ts
│   └── server.ts
└── test/
    └── app.test.ts
```

## File-by-file description

- package.json: Express, Zod, supertest, Node/Express typings, and quality scripts. It must not contain route logic.
- README.md: project contract, tree, milestones, and acceptance commands. It must not include the reference implementation.
- tsconfig.json: strict NodeNext settings and Node/Vitest global types. It must exclude dist.
- src/app.ts: exports createNotesApp(): Express. It owns routes, JSON parser, and validation. It must not bind a port, read environment variables, or contain persistence calls.
- src/server.ts: validates PORT, creates an HTTP server, and listens. It must not define route handlers or database logic.
- test/app.test.ts: supertest coverage for health, create/list, and invalid requests. It must not require a listening socket.

## Step-by-step build guide

1. Write down each route's method, path, success status, response headers, and JSON shape.
2. Implement the same basic route using node:http and observe that routing and body parsing are manual.
3. Create an Express app factory and install express.json with a size limit.
4. Add health, list, and create routes.
5. Parse request bodies from unknown runtime input with a Zod schema.
6. Return Location on creation and validate invalid input as 400.
7. Test the app factory with supertest and no bound port.

## Acceptance criteria

```bash
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All three HTTP tests pass. Invalid input does not create a note.

## Stretch goals

- Add HEAD and OPTIONS behavior and document their semantics.
- Add ETag and conditional GET handling for the list representation.
- Add a tenant header only as a validated demo, then replace it with authentication in later chapters.
