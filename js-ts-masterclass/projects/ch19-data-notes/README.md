# Chapter 19 project: repository-first notes service

Build a repository boundary that can use an in-memory fake in unit tests and a PostgreSQL implementation later. The chapter SQL examples are parameterized and keep locking-critical decisions visible.

## Functional requirements

1. Create notes with a tenant identifier and normalized title.
2. List notes for one tenant only.
3. Return bounded cursor pages with stable ordering.
4. Reject invalid limits before repository I/O.
5. Keep SQL parameterized; never concatenate user input into SQL.

## Non-functional requirements

Use strict TypeScript, an interface for the repository port, deterministic tests, and no global database singleton. A real PostgreSQL adapter is a follow-up exercise; this reference workspace is fully runnable without a database server.

## File structure

```text
ch19-data-notes/
├── package.json
├── tsconfig.json
├── src/
│   ├── repository.ts
│   └── service.ts
└── test/
    └── service.test.ts
```

## File-by-file contract

- package.json: scripts and development dependencies only.
- tsconfig.json: strict NodeNext compiler settings.
- src/repository.ts: Note, CreateNote, Page, NotesRepository, and InMemoryNotesRepository. It must not contain HTTP or Express code.
- src/service.ts: NotesService with create and list methods. It must not know SQL syntax.
- test/service.test.ts: unit tests and tenant-boundary assertions. It must not require PostgreSQL.

## Build guide

1. Define a repository interface before choosing an ORM.
2. Normalize and validate command data in the service.
3. Implement cursor pagination with a stable key.
4. Write the PostgreSQL version with parameter placeholders and a composite tenant predicate.
5. For money-moving work, open a transaction, lock rows in stable order with SELECT FOR UPDATE, perform all invariant checks, and commit only after the outbox record is inserted.

## Acceptance criteria

```bash
npm install
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All commands pass with four tests.

## Stretch goals

- Add a pg adapter and an integration test selected by DATABASE_URL.
- Add a Drizzle schema and migration for notes with a tenant composite index.
- Compare offset and cursor pagination with an EXPLAIN plan.
