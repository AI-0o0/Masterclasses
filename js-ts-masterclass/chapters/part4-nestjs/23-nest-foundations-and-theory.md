# 23 · NestJS Foundations and Theory

## Overview

Nest gives a backend team a module graph, decorators, dependency injection, lifecycle hooks, guards, pipes, interceptors, and exception filters. It does not remove HTTP or JavaScript; it organizes those mechanisms. Because the previous parts exposed Express and the event loop, we can now explain what Nest adds and what it hides.

## Learning objectives

- Explain how Nest modules, controllers, providers, and the DI container fit together.
- Describe legacy decorator metadata and the distinction from standard TC39 decorators.
- Choose singleton, request, or transient provider scope deliberately.
- Use custom provider tokens and dynamic-module patterns.
- Explain circular dependencies and the limits of forwardRef.
- Trace the full Nest request lifecycle in order.
- Test a provider graph with Test.createTestingModule.


## The running example and the problem Nest solves

The running example is the chapter project: a notes service with a `NotesController`, a `NotesService`, and an `AppModule`. It is deliberately tiny; the point is the machinery around one route, which is the same machinery a large service uses for hundreds of routes. Examples below extend that service rather than starting a new application.

In plain Express you decide everything: routes, how handlers obtain clients, how tests substitute fakes. Fine for a small service, painful when ten developers invent different answers. Nest trades freedom for fixed answers:

- A **module** declares which controllers and providers belong together and what other modules may use.
- A **controller** maps an HTTP route to a call into application code. It should stay thin.
- A **provider** is any class or value the container can construct and inject: a service, repository, client, or configuration object.
- The **DI container** builds the object graph at startup and hands each consumer the dependencies its constructor asked for.

Nest does not replace Node, the event loop, HTTP, or SQL; the default adapter runs on Express and a blocking loop in a provider still blocks every request. It organizes construction and request processing, nothing more.

> **Rule of Thumb** "Which object exists, who may use it, how long does it live": Nest has an opinion. "What does this business rule mean": it does not. Keep rules in providers you could test without HTTP.

## Decorators and metadata

Nest 12 still uses the legacy TypeScript decorator model for its core programming model. A decorator is a function applied while a class or member is defined. reflect-metadata stores metadata under keys that Nest later reads while building its graph. experimentalDecorators enables the legacy transform; emitDecoratorMetadata emits design-type metadata for supported declarations.

Standard TC39 decorators have a different proposal shape and initialization model. Do not assume a decorator written for one model can be moved to the other by changing a compiler flag. Metadata is also not validation: a parameter typed as string does not reject a number in an incoming JSON object.

~~~mermaid
flowchart LR
  A[decorated class] --> B[metadata on constructor and methods]
  B --> C[Nest scanner]
  C --> D[module graph and providers]
  D --> E[request execution]
~~~

### Predict the output 1

~~~js
const metadata = { injectable: true };
console.log(metadata.injectable);
~~~

<details><summary>Answer</summary>

true. Metadata is ordinary data attached to a class definition; Nest reads it during graph construction.

</details>

### Predict the output 2

~~~js
const provider = { id: 1 };
const alias = provider;
alias.id += 1;
console.log(provider.id);
~~~

<details><summary>Answer</summary>

2. A singleton provider is one object reference shared by consumers in the module graph.

</details>

### Predict the output 3

~~~js
const order = [];
order.push("middleware");
order.push("guard");
order.push("interceptor:before");
order.push("pipe");
order.push("handler");
order.push("interceptor:after");
console.log(order.join(" -> "));
~~~

<details><summary>Answer</summary>

middleware -> guard -> interceptor:before -> pipe -> handler -> interceptor:after. Interceptors wrap the handler, so their after section resumes when the handler observable completes.

</details>

### Runnable experiment

<!-- source-file: solutions/ch23/examples/lifecycle/run.ts -->
~~~ts
const order = [
  "middleware",
  "guard",
  "interceptor:before",
  "pipe",
  "handler",
  "interceptor:after",
];
console.log(order.join(" -> "));
~~~

Expected output:

~~~text
middleware -> guard -> interceptor:before -> pipe -> handler -> interceptor:after
~~~

This trace is a deterministic model of the request path. A real Nest application adds route matching and may invoke exception filters when a guard, pipe, or handler throws. The important shape is that middleware runs first, guards decide whether the route may continue, interceptors wrap execution, pipes transform arguments, and filters map uncaught errors.

> **Common misconception** Decorators execute on every request. Class and method decorators execute while definitions are evaluated; guards, pipes, and interceptors are the request-time behavior that metadata helps configure.

> **Interview Question** What does emitDecoratorMetadata provide? **Model answer:** It emits supported design-type metadata such as a parameter's constructor, which Nest can read through reflect-metadata. It does not produce a runtime schema for arbitrary values or generics.


### What the common decorators actually record

Each decorator records a small piece of metadata; the scanner combines those pieces into the module graph. Reading them as declarations, not magic, makes error messages easier to interpret:

| Decorator | Placed on | What it records |
| --- | --- | --- |
| `@Module({...})` | class | imports, controllers, providers, and exports for one graph boundary |
| `@Controller("notes")` | class | the route prefix for every handler in the class |
| `@Get()`, `@Post()`, `@Get(":id")` | method | HTTP method and path suffix for that handler |
| `@Injectable()` | class | this class may be constructed by the container, plus optional scope |
| `@Inject(TOKEN)` | constructor parameter | resolve this parameter by TOKEN, not by its declared type |
| `@Body()`, `@Param("id")`, `@Query()` | handler parameter | where this argument comes from |
| `@UseGuards/Pipes/Interceptors/Filters(...)` | class or method | request-time behavior bound to that scope |

A decorator argument is evaluated when the class is defined, so `@Controller(process.env.PREFIX)` reads the environment at import time, not per request. Metadata attaches to the class object itself, so importing the same class through two paths (compiled copy and source copy) can create two distinct tokens that look identical in an error.

The project sets `experimentalDecorators` and `emitDecoratorMetadata` in `tsconfig.json`. The second emits constructor parameter types as metadata, which is how Nest knows `constructor(private readonly notes: NotesService)` means "inject the `NotesService` token" without an explicit `@Inject`.

### Why you cannot inject an interface directly

Interfaces are erased at compile time, so no `NotesRepository` value exists at runtime for the container to look up. Injecting by interface type alone fails at startup.

Give the abstraction a runtime token, usually a `Symbol`:

~~~ts
import { Inject, Injectable } from "@nestjs/common";

export const NOTES_REPOSITORY = Symbol("NOTES_REPOSITORY");

export interface NotesRepository { list(): readonly Note[]; }

@Injectable()
export class NotesService {
  public constructor(
    @Inject(NOTES_REPOSITORY) private readonly repo: NotesRepository,
  ) {}

  public list(): readonly Note[] { return this.repo.list(); }
}
~~~

Key habit: depend on an interface plus a token at replaceable boundaries (database, clock, queue, HTTP client), and on the concrete class only for simple internal services. Chapter 26 reuses this for cache and queue ports.

> **Common misconception** `@Injectable()` makes a class findable anywhere. It only marks it constructible. It must still be listed in a module's `providers`, and exported plus imported before other modules can use it.

### Custom decorators: metadata you define

Attach your own metadata with `SetMetadata`; read it in a guard with `Reflector`:

~~~ts
import { SetMetadata } from "@nestjs/common";

export const ROLES_KEY = "roles";
export const Roles = (...roles: string[]) => SetMetadata(ROLES_KEY, roles);
// Usage on a handler: @Roles("admin")
~~~

~~~ts
import { CanActivate, ExecutionContext, Injectable } from "@nestjs/common";
import { Reflector } from "@nestjs/core";

@Injectable()
export class RolesGuard implements CanActivate {
  public constructor(private readonly reflector: Reflector) {}

  public canActivate(context: ExecutionContext): boolean {
    const roles = this.reflector.getAllAndOverride<string[] | undefined>(
      ROLES_KEY,
      [context.getHandler(), context.getClass()],
    );
    if (roles === undefined) return true;
    const request = context.switchToHttp().getRequest<{
      user?: { roles: string[] };
    }>();
    return request.user?.roles.some((role) => roles.includes(role)) ?? false;
  }
}
~~~

`getAllAndOverride` checks the handler first, then the class, so method-level `@Roles` wins. A parameter decorator from `createParamDecorator` similarly extracts one value from the `ExecutionContext`. Keep custom decorators thin: read metadata or extract a value, never run business logic.

## Modules, providers, and inversion of control

The module is a graph boundary. Controllers expose transport endpoints. Providers contain reusable behavior and are resolved by tokens. The container constructs providers, resolves constructor dependencies recursively, caches singleton instances, and makes explicit overrides possible in tests.

Custom providers can use a class, a value, a factory, or an existing token. A factory is useful for configuration-dependent clients. A dynamic module returns a module metadata object whose imports and providers are chosen by a registration method such as forRoot or forRootAsync.


### The first complete application

The chapter project, file by file. The service owns data, knows nothing of HTTP:

~~~ts
// notes.service.ts
import { Injectable } from "@nestjs/common";

export type Note = Readonly<{ id: string; title: string }>;

@Injectable()
export class NotesService {
  private readonly notes: Note[] = [
    { id: "note-1", title: "Understand the request lifecycle" },
  ];

  public list(): readonly Note[] { return this.notes; }
}
~~~

The controller maps the route and delegates:

~~~ts
// notes.controller.ts (imports omitted)

@Controller("notes")
export class NotesController {
  public constructor(private readonly notes: NotesService) {}

  @Get()
  public list() { return { data: this.notes.list() }; }
}
~~~

The module declares the graph: `providers` registers the service token, `controllers` makes Nest scan for routes:

~~~ts
// app.module.ts (imports omitted)

@Module({ controllers: [NotesController], providers: [NotesService] })
export class AppModule {}
~~~

`main.ts` is the composition root: it imports `reflect-metadata`, calls `NestFactory.create(AppModule)`, then `app.listen(port)`. `create` scans the graph, constructs providers in dependency order, and registers routes before `listen` opens the socket. If a provider cannot be resolved, startup fails before any request is accepted: a wiring mistake is a startup error, not a 500 on the first user request.

### Module visibility: providers are private by default

Split a growing service into feature modules, one per domain area. A provider is visible only inside its module unless exported there and imported elsewhere:

~~~ts
@Module({
  controllers: [NotesController],
  providers: [NotesService, InMemoryNotesRepository],
  exports: [NotesService],
})
export class NotesModule {}

@Module({ imports: [NotesModule] })
export class AppModule {}
~~~

`InMemoryNotesRepository` stays private; other modules receive `NotesService` only. That encapsulation defends against a graph where everything injects everything. Controllers are never exported or injected. A module may re-export an imported module; use that sparingly for facades. `@Global()` removes the need to import anywhere: fine for universal infrastructure such as configuration, a smell for feature modules because it hides who depends on whom.

### How the container resolves a graph

At startup Nest, for each module: (1) registers every provider under its token, (2) reads constructor metadata to learn dependencies, (3) constructs dependencies before dependents, reusing cached singletons, (4) instantiates controllers and binds routes, (5) runs lifecycle hooks, then accepts traffic.

Constructor injection is preferred: dependencies are visible in one place and the object is complete when it exists. Property injection hides dependencies; treat it as an exception. `@Optional()` allows an absent dependency (Nest passes `undefined`); use it only when the code handles that case.

The common startup error "Nest can't resolve dependencies of X" means one of three things: the dependency is not in any reachable module's `providers`, it is not exported by its owning module, or its token was never registered (often an interface without `@Inject`). The error's argument index tells you which parameter failed.

### Custom providers: class, value, factory, alias

Listing a class in `providers` is shorthand for `{ provide: NotesService, useClass: NotesService }`. The long form gives four tools:

~~~ts
@Module({
  providers: [
    { provide: NOTES_REPOSITORY, useClass: InMemoryNotesRepository },
    { provide: "NOTES_PAGE_SIZE", useValue: 50 },
    {
      provide: "NOTES_CLIENT",
      inject: ["NOTES_PAGE_SIZE"],
      useFactory: (pageSize: number) => new NotesClient(pageSize),
    },
    { provide: "LEGACY_NOTES", useExisting: NotesService },
    NotesService,
  ],
})
export class NotesModule {}
~~~

Choosing between them:

- **useClass**: an interface token needs a real implementation, or implementations swap per environment.
- **useValue**: configuration, constants, test fakes. The value is used as-is, never cloned.
- **useFactory**: construction needs configuration or another provider, such as a database client from a connection string. `inject` order matches factory parameters. An `async` factory is awaited at startup, so a failing connection fails startup, not the first request. Keep factories fast.
- **useExisting**: two tokens, same instance, such as during a rename.

Prefer `Symbol` or class tokens over strings, which can collide (`"CONFIG"` chosen twice). Export the token beside its interface.

### Dynamic modules: forRoot and forRootAsync

A static module has fixed providers. A dynamic module's providers are chosen by the caller, which is how libraries accept configuration, via a static `forRoot(options)` returning a `DynamicModule`:

~~~ts
import { DynamicModule, Module } from "@nestjs/common";

export const STORAGE_OPTIONS = Symbol("STORAGE_OPTIONS");
type StorageOptions = Readonly<{ bucket: string }>;

@Module({})
export class StorageModule {
  public static forRoot(options: StorageOptions): DynamicModule {
    return {
      module: StorageModule,
      providers: [{ provide: STORAGE_OPTIONS, useValue: options }, StorageService],
      exports: [StorageService],
    };
  }
}
 // imports: [StorageModule.forRoot({ bucket: "notes" })]
~~~

`forRootAsync` covers options that come from another provider: the caller passes `imports`, `inject`, and a `useFactory` returning the options, registered under the options token. Use dynamic modules only for reusable infrastructure needing caller configuration; feature modules are simpler as plain `@Module` plus a config provider (Chapter 24).

Provider scopes trade reuse against isolation. Singleton is the default and is appropriate for stateless services and pools. Request scope creates a provider per request and costs more graph construction; it can carry request context when AsyncLocalStorage is not enough. Transient scope creates a new instance for each consumer. Scope must match state ownership, not a desire for fresh instances.


### Provider scopes in code, and scope bubbling

In code:

~~~ts
import { Inject, Injectable, Scope } from "@nestjs/common";
import { REQUEST } from "@nestjs/core";

@Injectable() // singleton: one instance for the whole application
export class NotesService {}

@Injectable({ scope: Scope.REQUEST }) // one instance per incoming request
export class RequestContext {
  public constructor(
    @Inject(REQUEST)
    private readonly request: { headers: Record<string, string | string[] | undefined> },
  ) {}

  public requestId(): string | undefined {
    const v = this.request.headers["x-request-id"];
    return Array.isArray(v) ? v[0] : v;
  }
}

@Injectable({ scope: Scope.TRANSIENT }) // a new instance per consumer
export class IdGenerator {
  private counter = 0;
  public next(): number { return ++this.counter; }
}
~~~

Three subtleties matter:

- **Scope bubbles upward.** A singleton injecting a request-scoped provider cannot stay a singleton, so Nest makes every consumer request-scoped too, including the controller. One request-scoped leaf can turn a subtree into per-request construction: the main performance trap here.
- **Transient means per consumer, not per call.** Injected into a singleton, it is created once, when that singleton is constructed.
- **Singleton state is shared.** A mutable field is visible to every concurrent request. Caches and pools belong there; per-request data does not. The classic bug: storing the "current user" on a singleton and reading another user's value after an `await`.

Default to singleton. Request scope only for data that cannot be an argument or ride in `AsyncLocalStorage`; transient when each consumer needs isolated mutable state. Before changing scope to fix a sharing bug, check whether the state should be a local variable or parameter.

### Mid-chapter task: provider scopes

Create singleton, request, and transient providers that expose an instance ID. Send two requests and explain which IDs are shared. Difficulty: Medium. Reference: [provider scopes](../../solutions/ch23/tasks/provider-scopes.md).

## Circular dependencies and lifecycle hooks

Circular dependencies usually indicate two modules know too much about one another. forwardRef can defer token resolution and break construction order, but it does not fix a design cycle or make initialization order intuitive. Prefer an extracted port or coordinator. Lifecycle hooks such as OnModuleInit and OnApplicationShutdown are useful for starting and draining resources; make shutdown idempotent.

Nest's Express adapter still handles HTTP connections. Fastify is an alternative adapter with different middleware and plugin APIs. Code that depends on Express-specific request objects should stay at the outer edge.


### Circular dependencies in code, and why forwardRef is a last resort

A cycle usually looks like this (both sides use `forwardRef`):

~~~ts
@Injectable()
export class NotesService {
  public constructor(
    @Inject(forwardRef(() => TagsService))
    private readonly tags: TagsService,
  ) {}
}

// TagsService mirrors this, injecting NotesService the same way.
~~~

`forwardRef` wraps the token in a function so Nest defers reading it until both classes exist; without it, one side may reference a still-`undefined` class during module loading. The same wrapper works for module imports: `imports: [forwardRef(() => TagsModule)]`.

Treat it as a warning sign: order is fragile, a responsibility is likely misplaced, and neither unit tests alone.

Better fixes, in order of preference:

1. **Extract the shared part** into its own provider that both inject. Most cycles die here.
2. **Introduce a port**: one side depends on an interface token, the other implements it, so the arrow points one way.
3. **Use an event or a coordinator** when A merely notifies B, or a small service calls both (events in Chapter 26).
4. **Resolve lazily with `ModuleRef`**: `moduleRef.get(Token)` at method time breaks the construction cycle. An escape hatch, not a design.

> **Interview Question** Does `forwardRef` fix a cycle? **Model answer:** It defers token resolution so both sides can be constructed. The design cycle remains, with fragile order and no isolated tests. Extract a shared provider or a port.

### Lifecycle hooks: startup and shutdown order

Providers implement lifecycle interfaces to run code at defined points, in this order:

| Phase | Hook | Typical use |
| --- | --- | --- |
| Startup | `onModuleInit()` | initialize this provider after its dependencies exist |
| Startup | `onApplicationBootstrap()` | start work that needs the whole graph ready, such as a scheduler |
| Shutdown | `onModuleDestroy()` | release this provider's resources |
| Shutdown | `beforeApplicationShutdown(signal?)` | stop accepting new work, begin draining |
| Shutdown | `onApplicationShutdown(signal?)` | final cleanup, close pools and clients |

~~~ts

@Injectable()
export class NotesService implements OnModuleInit, OnApplicationShutdown {
  private closed = false;

  public onModuleInit(): void {} // dependencies exist; warm caches here

  public async onApplicationShutdown(): Promise<void> {
    if (this.closed) return; // idempotent
    this.closed = true; // close pools and flush buffers here
  }
}
~~~

Opt in to signal-driven shutdown at bootstrap:

~~~ts
const app = await NestFactory.create(AppModule);
app.enableShutdownHooks();
await app.listen(3000);
~~~

Without it, `SIGTERM` kills the process without hooks and drops in-flight work. Hooks may be `async` and are awaited, but one that never resolves blocks shutdown until force-kill, so give drains a deadline. Chapter 26 covers draining and readiness; here, note construction, initialization, and teardown are separate moments, each with a hook.

## Full request lifecycle

For a successful HTTP request, the practical order is middleware, guards, interceptors before, pipes, handler, interceptors after. Exception filters handle uncaught exceptions after the failing stage. A guard can stop the request before pipes run; a pipe can reject before the handler; an interceptor can transform the result or catch and rethrow errors.


### Stage by stage: what each part may and may not do

Putting logic in the wrong stage produces mysterious bugs. For a successful request:

| Stage | Job | May it stop the request? |
| --- | --- | --- |
| Middleware | raw request/response work | yes, by ending the response |
| Guard | may this caller reach the handler? | yes, `false` (403) or throw |
| Interceptor (before) | wrap everything after it | yes, by throwing or returning early |
| Pipe | transform/validate one argument | yes, by throwing (400) |
| Handler | run the use case, return a value | n/a |
| Interceptor (after) | transform or observe the result | may replace result or error |
| Exception filter | map uncaught exception to response | n/a, last resort |

Within a stage, binding scope decides order: global, controller, route on the way in; reverse on the way out for interceptors and filters. Pipes also run at parameter level. Register global pieces in `main.ts` (`app.useGlobalGuards(...)`) or via `APP_GUARD` / `APP_PIPE` / `APP_INTERCEPTOR` / `APP_FILTER` tokens when they need dependencies. Middleware binds in a module's `configure(consumer)` via `consumer.apply(RequestIdMiddleware).forRoutes("*")`, with the Express shape `use(req, res, next)`.

~~~ts
// Guard: false yields 403; throwing yields the thrown status.
@Injectable()
export class ApiKeyGuard implements CanActivate {
  public canActivate(context: ExecutionContext): boolean {
    const req = context.switchToHttp().getRequest<{
      headers: Record<string, string | string[] | undefined>;
    }>();
    return req.headers["x-api-key"] === process.env.API_KEY;
  }
}

// Pipe: transform one argument; throw to reject with 400.
@Injectable()
export class TrimPipe implements PipeTransform<string, string> {
  public transform(value: string): string { return value.trim(); }
}
~~~

~~~ts
// Interceptor: wraps the handler; next.handle() is an Observable.
import { CallHandler, ExecutionContext, Injectable, NestInterceptor } from "@nestjs/common";
import { finalize, Observable } from "rxjs";

@Injectable()
export class TimingInterceptor implements NestInterceptor {
  public intercept(_ctx: ExecutionContext, next: CallHandler): Observable<unknown> {
    const started = Date.now();
    return next.handle().pipe(
      finalize(() => console.log("handler ms", Date.now() - started)),
    );
  }
}

// Exception filter: last resort for uncaught exceptions of the caught type.
@Catch(HttpException)
export class HttpErrorFilter implements ExceptionFilter {
  public catch(exception: HttpException, host: ArgumentsHost): void {
    const res = host.switchToHttp().getResponse<{
      status: (code: number) => { json: (body: unknown) => void };
    }>();
    res.status(exception.getStatus()).json({ error: exception.message });
  }
}
~~~

Consequences of the order:

- Guards run **before** pipes, so they cannot rely on a validated body. Authenticate from headers; validate in a pipe. An unauthorized caller with a malformed body gets 403, not 400.
- With `finalize`, an interceptor's after-section runs even when the handler throws. Code after `next.handle()` without an operator does not wait, because `handle()` returns an observable immediately: the most common interceptor bug.
- A filter sees only exceptions escaping guard, pipe, handler, or interceptor. If an interceptor converts an error, the filter never sees the original. One layer owns error mapping; the other only observes.
- Middleware does not know which handler will run. Logic needing route metadata belongs in a guard or interceptor, where `ExecutionContext` exposes handler and class.

### Mapping Nest back to Express

This all sits on Part 3 mechanisms. The mapping tells you where to look when behavior surprises you:

| Express concept | Nest equivalent | Difference that matters |
| --- | --- | --- |
| `app.use(fn)` | middleware via `configure()` | same raw req/res/next shape |
| `app.get("/notes", handler)` | `@Controller` plus `@Get` | route table built from metadata at startup |
| handler function | controller method | return value is serialized for you; no `res.json` needed |
| manual `new Service(client)` wiring | providers plus DI container | construction order and lifetime are declared, not coded |
| auth / validation middleware | guard / pipe | guard knows the handler and metadata; pipe is bound to one argument |
| wrapper middleware with `next` callback | interceptor | RxJS observable instead of callback; `finalize` for cleanup |
| error-handling middleware (4 args) | exception filter | typed by exception class with `@Catch` |
| `app.listen(port)` | `NestFactory.create` then `app.listen` | graph construction and route binding happen before listen |

`@Res()` switches a handler to manual response mode: no serialization of the return value, interceptors see no result. Use it only for streaming-like cases, at the edge. Likewise for Fastify: providers and controllers port cleanly, Express-touching code does not.

### Mid-chapter task: decorator metadata

Inspect Reflect.getMetadata for a controller method and explain what metadata records and what it cannot infer, such as a generic type or runtime validation schema. Difficulty: Hard. Reference: [decorator metadata](../../solutions/ch23/tasks/decorator-metadata.md).


## Testing the provider graph

`Test.createTestingModule` builds the same graph in a module you control; the project resolves the real service via `module.get(NotesService)` after `compile()`, no socket opened.

The power move is overriding one provider before compilation:

~~~ts
const fakeRepository: NotesRepository = {
  list: () => [{ id: "test-1", title: "From the fake" }],
};

const module = await Test.createTestingModule({ imports: [NotesModule] })
  .overrideProvider(NOTES_REPOSITORY).useValue(fakeRepository).compile();

const service = module.get(NotesService);
console.log(service.list()[0]?.title); // From the fake
await module.close();
~~~

Keep these tests honest:

- Override by the **actual token**. Overriding the concrete class when the service injects `NOTES_REPOSITORY` changes nothing, and the test silently exercises the real implementation.
- `module.get(Token)` returns the singleton; for request/transient scope use `await module.resolve(Token)` for a fresh instance.
- Always `await module.close()`; skipping it leaks timers and connections and hangs Jest.
- This proves wiring against fakes, not that the real database or queue works; that needs an integration test (Chapter 26).
- For HTTP tests, `app.init()` without `listen`, then Supertest against `app.getHttpServer()`: full lifecycle, no public port.

> **Idiomatic way** Unit-test providers through a testing module; add thin HTTP tests only for lifecycle pieces. Do not re-test business rules through HTTP.

## Common mistakes

Real failure modes, with symptoms:

1. **Forgot to register the provider.** "Nest can't resolve dependencies" at startup. `@Injectable()` alone registers nothing; add the class to `providers`.
2. **Forgot to export or import.** Same symptom. Check both sides of the module boundary.
3. **Injecting an interface without a token.** Resolution fails for an argument whose type looks correct. Interfaces are erased; use `@Inject(TOKEN)`.
4. **Mutable per-request state on a singleton.** Users occasionally see each other's data, worse under load. Pass the value as an argument or use request scope deliberately.
5. **Request scope everywhere "to be safe".** Mysterious latency; the controller became request-scoped too, because scope bubbles to every consumer.
6. **Business logic in the controller.** It gets duplicated in the next controller or consumer. Providers own rules.
7. **Expecting metadata to validate input.** A handler typed `id: number` receives the string `"abc"`. Types do not inspect request data; a pipe does (Chapter 24).
8. **Interceptor code after `next.handle()` assuming the handler finished.** Timing logs near zero. `handle()` returns an observable immediately; use `tap`, `map`, or `finalize`.
9. **Using `@Res()` and still returning a value.** Empty or hanging responses. `@Res()` means manual mode; send the response yourself.
10. **Reaching for `forwardRef` first.** The app boots, but constructors observe half-built collaborators. Extract a shared provider or a port first.
11. **Making every module global.** Dependencies become invisible. Reserve `@Global()` for universal infrastructure.
12. **Not closing the testing module.** Jest hangs after tests pass. `await module.close()` releases handles.

## Decision reasoning: Nest, plain Express, and how much structure

- **Choose Nest** when several developers maintain the service, the domain has real module boundaries, you want standard answers for DI, validation, guards, and testing, or it will grow queues and schedules (Chapter 26).
- **Choose plain Express** for a handful of routes, an unknown-shaped prototype, or a team with strong conventions. Constructor injection by hand still works; you wire the graph yourself.
- **Either way**, keep providers taking and returning plain values where it matters, so they stay testable and portable.

Inside Nest, three questions decide most choices: who may use this provider (module placement and exports), how long it lives and what state it holds (scope, singleton by default), and what might replace it (interface token versus concrete class).

## Chapter project: Nest foundations

Complete the [project specification](../../solutions/ch23/project/README.md). It uses a real Nest module graph and Jest testing module, without opening a socket during tests.

## Recap

- Nest decorators attach metadata; request hooks perform runtime work.
- Modules define graph boundaries and provider visibility.
- The DI container constructs and caches providers by token.
- Singleton, request, and transient scopes have different cost and state behavior.
- forwardRef defers a cycle; it does not make a cycle healthy.
- The normal lifecycle is middleware, guards, interceptors, pipes, handler, then interceptor completion.
- Nest's Express adapter still rests on Node HTTP semantics.


## Self-check quiz

1. Predict the lifecycle trace for a successful request.
2. What does a guard decide?
3. Why can request scope be expensive?
4. What is the purpose of a custom provider token?
5. Why is metadata not runtime validation?

<details><summary>Answers</summary>

1. middleware -> guard -> interceptor before -> pipes -> handler -> interceptor after.
2. Whether execution may continue to the route handler.
3. Nest must construct and dispose a provider graph for each request rather than reuse one instance.
4. It decouples a consumer from a concrete class and enables values, factories, aliases, and test overrides.
5. Metadata describes declarations; it does not inspect or reject arbitrary request values.

</details>


## Additional self-check

1. A provider is listed in `NotesModule` but another module cannot inject it. Name the two declarations to check.
2. A singleton service stores the current user ID in a field during a request. What goes wrong under concurrency, and what are two fixes?
3. An interceptor logs duration immediately after calling `next.handle()`, without operators. What does it actually measure?
4. When is a dynamic module justified, and when is a plain module plus a config provider simpler?

<details><summary>Answers</summary>

1. `exports` in `NotesModule` must include it, and the consuming module must import `NotesModule`. Providers are private by default.
2. Concurrent requests share the instance, so after an `await` the field may hold another user's ID. Pass it as an argument, carry it in `AsyncLocalStorage`, or use request scope knowing it bubbles.
3. Only the time to create the observable, near zero. Duration belongs in `finalize`.
4. When reusable infrastructure needs caller-supplied configuration at registration. For a feature module, a plain module plus a config provider is simpler.

</details>

### Extra tasks

- Move the service behind a `NOTES_REPOSITORY` token and prove overriding the token changes the output. Difficulty: Medium.
- Add a guard, interceptor, and pipe that log their stage; record the order for one successful and one rejected request. Difficulty: Medium.

## Further reading

- Nest fundamentals, custom providers, scopes, and lifecycle events documentation.
- TypeScript decorators, the TC39 decorators proposal, and reflect-metadata.
- Nest request lifecycle and testing documentation, Express 5, Node docs, the TypeScript Handbook, javascript.info, and the ECMAScript specification.

- [Nest modules](https://docs.nestjs.com/modules), [providers](https://docs.nestjs.com/providers), and [custom providers](https://docs.nestjs.com/fundamentals/custom-providers)
- [Nest injection scopes](https://docs.nestjs.com/fundamentals/injection-scopes), [circular dependencies](https://docs.nestjs.com/fundamentals/circular-dependency), and [dynamic modules](https://docs.nestjs.com/fundamentals/dynamic-modules)
- [Nest middleware](https://docs.nestjs.com/middleware), [guards](https://docs.nestjs.com/guards), [pipes](https://docs.nestjs.com/pipes), [interceptors](https://docs.nestjs.com/interceptors), and [exception filters](https://docs.nestjs.com/exception-filters)
- [Nest lifecycle events](https://docs.nestjs.com/fundamentals/lifecycle-events) and [testing](https://docs.nestjs.com/fundamentals/testing)
- [Nest middleware](https://docs.nestjs.com/middleware), [guards](https://docs.nestjs.com/guards), [pipes](https://docs.nestjs.com/pipes), [interceptors](https://docs.nestjs.com/interceptors), [exception filters](https://docs.nestjs.com/exception-filters), [lifecycle events](https://docs.nestjs.com/fundamentals/lifecycle-events), and [testing](https://docs.nestjs.com/fundamentals/testing)
