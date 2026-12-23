# 28 · Shipping Node and TypeScript Services

## Overview

Shipping is part of backend engineering: a reproducible build, a small non-root container, validated configuration, a CI gate, and a rollout that checks readiness. This chapter takes the Nest service from a local workspace to a deployable image and explains what each layer can and cannot guarantee.

## Learning objectives

- Build a production image in multiple stages and run it as a non-root user.
- Explain why npm ci and a committed lockfile matter for repeatable installs.
- Separate build dependencies from runtime dependencies.
- Write a local Compose environment for API, worker, PostgreSQL, and NATS.
- Gate a change with typecheck, lint, format, tests, build, and dependency audit.
- Describe environment promotion, health checks, semantic versioning, and Kubernetes basics.

## Image and container boundaries

A multi-stage image separates dependency installation and compilation from the final runtime. The final image copies built files and production dependencies, includes only required runtime material, and runs with an unprivileged user. A lockfile plus npm ci makes the dependency graph reproducible; it does not make a dependency safe or remove known vulnerabilities.

~~~text
source + lockfile ─► build stage ─► compiled JS + prod dependencies
                                    │
                                    ▼
                         small non-root runtime image
~~~

The API and worker should use the same code image with different start commands. Environment values and secrets are injected at runtime, never baked into a layer. .dockerignore excludes node_modules, local env files, coverage, and build output that should not cross the Docker context.

> **Common misconception** A container image is a complete security boundary. It packages a process and its filesystem view; runtime permissions, network access, secrets, kernel controls, and patching still matter.

> **Rule of Thumb** Keep build tools in the build stage and copy only required runtime output. Run as a non-root UID and make health behavior explicit.

> **Interview Question** Why copy a lockfile into the dependency stage before application source? **Model answer:** Docker can cache dependency installation when source changes without changing the manifest or lockfile. The lockfile constrains the installed graph.

## Runnable experiment: lockfile install and image build

The project supplies a strict multi-stage Dockerfile and a local Compose definition. Run the following commands from the project root when Docker is available.

~~~bash
npm ci
npm run verify
docker compose config
docker compose up --build
~~~

Expected observation: npm verifies the lockfile and installs the declared dependency tree; Compose prints a normalized configuration before any containers start. The output of an image build is tool and cache dependent, so it is not stored as golden text.

### Predict the deployment choice 1

An image is running but cannot connect to PostgreSQL. Should liveness or readiness fail first?

<details><summary>Answer and reasoning</summary>

Readiness should fail if the API cannot serve its required operations. Liveness can remain successful so an orchestrator does not restart a healthy process repeatedly during a dependency outage.

</details>

### Predict the deployment choice 2

A commit changes only TypeScript source, not package.json or package-lock.json. Which Docker stage should be cached?

<details><summary>Answer and reasoning</summary>

The dependency installation layer should remain cacheable because its inputs have not changed. The build layer must rerun because it consumes source.

</details>

### Predict the deployment choice 3

A rolling deployment starts new pods before old pods stop. What signal should keep requests away from a new pod until it has initialized its DB pool?

<details><summary>Answer and reasoning</summary>

Readiness. Liveness tells the orchestrator that the process is functioning; readiness controls whether traffic should be sent to it.

</details>

## CI, promotion, and release metadata

CI should use the pinned Node major and npm ci, then run workspace typecheck, lint, format, tests, build, and an audit review. An audit exit code is a signal to investigate; do not suppress it or claim dependencies are clean when advisories exist. Cache npm's download cache rather than a platform-specific node_modules tree where portability matters.

Promote the same immutable image digest through environments. Supply environment-specific configuration at deployment, verify readiness, observe error rate and latency, and retain a rollback path. Semantic versioning communicates compatibility for published libraries; services should pair a version with a changelog and an operational release record.

~~~text
commit ─► CI checks ─► immutable image digest ─► staging ─► production
                                              │              │
                                         readiness gate   monitor/rollback
~~~

### Mid-chapter task: identify unsafe image contents

Review the project Dockerfile and .dockerignore. List every file that could contain credentials or unnecessary build output, then fix the build context and verify with docker compose config. Difficulty: Medium. Reference: [image review](../../solutions/ch28/tasks/image-review.md).

## Compose, orchestration, and operations

Compose gives developers a local network and named volumes for API, worker, PostgreSQL, and NATS. Compose dependencies order startup but do not prove a database is ready. Health checks and retryable connection initialization are still needed. Kubernetes adds declarative pods, deployments, services, secrets/configuration, probes, resource requests/limits, and rolling updates. It does not automatically make stateful data safe; PostgreSQL storage, backups, migrations, and restore practice remain separate operational work.

Graceful shutdown is part of the image contract. On SIGTERM, the API becomes unready and drains connections; the worker stops claiming work, drains within a deadline, and then closes broker/database resources. If the orchestrator termination grace period is shorter than the drain deadline, the process will be killed before finishing.

### Mid-chapter task: deployment timeline

Draw a timeline from SIGTERM to process exit for API and worker. Mark readiness, new work admission, in-flight completion, and dependency close. Difficulty: Hard. Reference: [shutdown timeline](../../solutions/ch28/tasks/shutdown-timeline.md).

## Chapter project: container and CI pipeline

Create a non-root multi-stage image, local Compose configuration, CI workflow, ignore file, and release checklist. The [project specification](../../solutions/ch28/project/README.md) includes the full tree, responsibilities, milestones, commands, and stretch goals. Docker image build and service integration status must be reported from actual runs; configuration validation alone is not a service test.

## Recap

- Use npm ci with a committed lockfile for reproducible dependency installation.
- Separate build and runtime image stages.
- Run with a non-root identity and pass secrets at runtime.
- A health check must distinguish liveness from readiness.
- Promote an immutable image digest between environments.
- Drain HTTP requests and jobs before dependencies close.
- Kubernetes probes do not replace backups or migration discipline.

## Self-check quiz

1. Why use multi-stage Docker builds?
2. What does npm ci verify?
3. Why can a process be live but not ready?
4. What does promoting the same image digest provide?
5. Why must the shutdown grace period exceed the worker drain deadline?

<details><summary>Answers</summary>

1. To keep compilers and build-only dependencies out of the runtime image.
2. It installs from the lockfile and fails when the lockfile does not match the package manifest.
3. The process may run correctly while a required service is unavailable or initialization is incomplete.
4. It keeps the tested artifact identical while configuration changes per environment.
5. Otherwise the orchestrator can forcibly terminate the process before it finishes draining work.

</details>

## Further reading

- [Node.js Docker best practices](https://github.com/nodejs/docker-node/blob/main/docs/BestPractices.md)
- [Dockerfile reference](https://docs.docker.com/reference/dockerfile/), [Compose](https://docs.docker.com/compose/), and [Docker security](https://docs.docker.com/engine/security/)
- [GitHub Actions for Node.js](https://docs.github.com/en/actions/tutorials/build-and-test-code/nodejs)
- [Kubernetes Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/), [probes](https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/), and [graceful termination](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/)
- [npm ci](https://docs.npmjs.com/cli/commands/npm-ci), [Node package docs](https://nodejs.org/api/packages.html), and the earlier shutdown and health-check chapters
