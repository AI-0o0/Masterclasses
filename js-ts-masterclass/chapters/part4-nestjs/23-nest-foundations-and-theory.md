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

## Modules, providers, and inversion of control

The module is a graph boundary. Controllers expose transport endpoints. Providers contain reusable behavior and are resolved by tokens. The container constructs providers, resolves constructor dependencies recursively, caches singleton instances, and makes explicit overrides possible in tests.

Custom providers can use a class, a value, a factory, or an existing token. A factory is useful for configuration-dependent clients. A dynamic module returns a module metadata object whose imports and providers are chosen by a registration method such as forRoot or forRootAsync.

Provider scopes trade reuse against isolation. Singleton is the default and is appropriate for stateless services and pools. Request scope creates a provider per request and costs more graph construction; it can carry request context when AsyncLocalStorage is not enough. Transient scope creates a new instance for each consumer. Scope must match state ownership, not a desire for fresh instances.

### Mid-chapter task: provider scopes

Create singleton, request, and transient providers that expose an instance ID. Send two requests and explain which IDs are shared. Difficulty: Medium. Reference: [provider scopes](../../solutions/ch23/tasks/provider-scopes.md).

## Circular dependencies and lifecycle hooks

Circular dependencies usually indicate two modules know too much about one another. forwardRef can defer token resolution and break construction order, but it does not fix a design cycle or make initialization order intuitive. Prefer an extracted port or coordinator. Lifecycle hooks such as OnModuleInit and OnApplicationShutdown are useful for starting and draining resources; make shutdown idempotent.

Nest's Express adapter still handles HTTP connections. Fastify is an alternative adapter with different middleware and plugin APIs. Code that depends on Express-specific request objects should stay at the outer edge.

## Full request lifecycle

For a successful HTTP request, the practical order is middleware, guards, interceptors before, pipes, handler, interceptors after. Exception filters handle uncaught exceptions after the failing stage. A guard can stop the request before pipes run; a pipe can reject before the handler; an interceptor can transform the result or catch and rethrow errors.

### Mid-chapter task: decorator metadata

Inspect Reflect.getMetadata for a controller method and explain what metadata records and what it cannot infer, such as a generic type or runtime validation schema. Difficulty: Hard. Reference: [decorator metadata](../../solutions/ch23/tasks/decorator-metadata.md).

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

## Further reading

- Nest fundamentals, custom providers, scopes, and lifecycle events documentation.
- TypeScript decorators, the TC39 decorators proposal, and reflect-metadata.
- Nest request lifecycle and testing documentation, Express 5, Node docs, the TypeScript Handbook, javascript.info, and the ECMAScript specification.
