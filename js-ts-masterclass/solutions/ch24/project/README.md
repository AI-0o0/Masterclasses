# Chapter 24 project: Nest data, validation, and configuration

Build a Nest HTTP slice with startup config validation, DTO transformation, provider tokens, and an in-memory repository. The chapter also specifies the Drizzle adapter boundary; real PostgreSQL integration is optional and must be marked unverified when no service is configured.

## Functional requirements

1. Parse PORT, NODE_ENV, and DATABASE_URL before serving requests.
2. Validate POST /v1/notes with a class DTO and global ValidationPipe.
3. Reject unknown DTO properties and trim the title.
4. Inject NotesRepository through a token and provide an in-memory adapter for tests.
5. Return response DTO-shaped objects rather than database rows.

## Non-functional requirements

Use strict TypeScript, do not put I/O in the domain, keep the real database provider in the platform layer, and test requests without PostgreSQL. Transactions must be passed through an explicit unit-of-work boundary rather than hidden in controller code.

## File structure

```text
ch24-nest-data-validation/
├── package.json
├── tsconfig.json
├── src/
│   ├── app.module.ts
│   ├── config.ts
│   ├── main.ts
│   ├── notes.controller.ts
│   ├── notes.dto.ts
│   ├── notes.repository.ts
│   └── notes.service.ts
└── test/
    └── notes.e2e.test.js
```

## File-by-file contract

- package.json: pinned Nest, Drizzle, PostgreSQL, validation, and Jest dependencies.
- tsconfig.json: strict NodeNext and legacy Nest decorator settings.
- src/config.ts: exports validateEnvironment(input). It must not open network connections.
- src/notes.dto.ts: exports CreateNoteDto with runtime validators. It must not contain persistence logic.
- src/notes.repository.ts: exports Note, CreateNote, NotesRepository, NOTES_REPOSITORY, and MemoryNotesRepository. A PostgreSQL adapter must remain an outer-layer implementation.
- src/notes.service.ts: exports NotesService and uses the repository token. It must not import Express or Drizzle.
- src/notes.controller.ts: exports NotesController for the HTTP contract. It must not return raw ORM entities.
- src/app.module.ts: composes config, controller, service, and provider. It must not listen on a port.
- src/main.ts: creates the Nest app, installs the global ValidationPipe, and listens.
- test/notes.e2e.test.js: checks DTO transformation and unknown-property rejection. It must close the app.

## Build guide

1. Validate environment variables with Zod in ConfigModule.forRoot.
2. Add DTO classes with class-validator decorators and class-transformer transforms.
3. Configure whitelist, forbidNonWhitelisted, and transform explicitly.
4. Define a repository token and inject it into the service.
5. Add a Drizzle provider using a bounded pg Pool and close it from a lifecycle provider.
6. Pass a transaction handle into repository methods for multi-service atomic work.
7. Map database models to response DTOs and test pagination and error shape.

## Acceptance criteria

```bash
npm install
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All commands pass with one HTTP test. The memory adapter is verified; real PostgreSQL and Drizzle migrations are unverified in this workspace.

## Stretch goals

- Add a Zod-based custom Nest Pipe and compare its inferred schema types with DTO classes.
- Add Drizzle table definitions and a committed migration.
- Add transaction-scoped repositories and a response pagination DTO.
