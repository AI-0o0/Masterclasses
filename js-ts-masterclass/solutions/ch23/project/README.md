# Chapter 23 project: Nest foundations

Build a minimal Nest service with a module, controller, injectable provider, and Jest testing module.

## Functional requirements

1. GET /notes returns one note through NotesController.
2. NotesService is resolved by the Nest dependency-injection container.
3. AppModule declares the controller and provider.
4. Jest resolves the same provider through Test.createTestingModule.

## Non-functional requirements

Use ESM, strict TypeScript, experimental decorator metadata required by Nest's legacy decorator model, and no global mutable service locator. The project does not bind a port during tests.

## File structure

```text
ch23-nest-foundations/
├── package.json
├── tsconfig.json
├── src/
│   ├── app.module.ts
│   ├── main.ts
│   ├── notes.controller.ts
│   └── notes.service.ts
└── test/
    └── notes.test.js
```

## File-by-file contract

- package.json: Nest and Jest scripts. It must not contain application logic.
- tsconfig.json: strict NodeNext settings plus decorator metadata flags.
- src/app.module.ts: exports AppModule and declares the graph. It must not open sockets.
- src/main.ts: composition root that creates and listens with NestFactory.
- src/notes.controller.ts: exports NotesController and maps GET /notes. It must not own storage.
- src/notes.service.ts: exports Note and NotesService. It must not import Express or a database client.
- test/notes.test.js: Jest test for the provider graph. It must close the testing module.

## Build guide

1. Add reflect-metadata before Nest bootstraps.
2. Define a provider with Injectable and inject it into a controller constructor.
3. Declare both classes in a module.
4. Compile the module with Test.createTestingModule and override providers in later tests.
5. Add middleware, guard, interceptor, pipe, and filter experiments and record the exact request lifecycle order.

## Acceptance criteria

```bash
npm install
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All commands pass with one Jest test. The Jest dependency tree reports audit findings in this environment and is recorded in PROGRESS.md.

## Stretch goals

- Add a lifecycle e2e test with Supertest and a temporary port.
- Add a custom provider token with useFactory and a request-scoped provider.
- Compare the Express adapter with a Fastify adapter in a separate branch.
