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

undefined

A multi-stage image separates dependency installation and compilation from the final runtime. The final image copies built files and production dependencies, includes only required runtime material, and runs with an unprivileged user. A lockfile plus npm ci makes the dependency graph reproducible; it does not make a dependency safe or remove known vulnerabilities.

```text
source + lockfile ─► build stage ─► compiled JS + prod dependencies
                                    │
                                    ▼
                         small non-root runtime image
```

The API and worker should use the same code image with different start commands. Environment values and secrets are injected at runtime, never baked into a layer. .dockerignore excludes node_modules, local env files, coverage, and build output that should not cross the Docker context.

> **Common misconception** A container image is a complete security boundary. It packages a process and its filesystem view; runtime permissions, network access, secrets, kernel controls, and patching still matter.

> **Rule of Thumb** Keep build tools in the build stage and copy only required runtime output. Run as a non-root UID and make health behavior explicit.

> **Interview Question** Why copy a lockfile into the dependency stage before application source? **Model answer:** Docker can cache dependency installation when source changes without changing the manifest or lockfile. The lockfile constrains the installed graph.

## Runnable experiment: lockfile install and image build

The project supplies a strict multi-stage Dockerfile and a local Compose definition. Run the following commands from the project root when Docker is available.

```bash
npm ci
make verify
docker compose config
docker compose up --build
```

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

undefined

CI should use the pinned Node major and npm ci, then run workspace typecheck, lint, format, tests, build, and an audit review. An audit exit code is a signal to investigate; do not suppress it or claim dependencies are clean when advisories exist. Cache npm's download cache rather than a platform-specific node_modules tree where portability matters.

Promote the same immutable image digest through environments. Supply environment-specific configuration at deployment, verify readiness, observe error rate and latency, and retain a rollback path. Semantic versioning communicates compatibility for published libraries; services should pair a version with a changelog and an operational release record.

```text
commit ─► CI checks ─► immutable image digest ─► staging ─► production
                                              │              │
                                         readiness gate   monitor/rollback
```

### Mid-chapter task: identify unsafe image contents

Review the project Dockerfile and .dockerignore. List every file that could contain credentials or unnecessary build output, then fix the build context and verify with docker compose config. Difficulty: Medium. Reference: [image review](../../solutions/ch28/tasks/image-review.md).

undefined

Compose gives developers a local network and named volumes for API, worker, PostgreSQL, and NATS. Compose dependencies order startup but do not prove a database is ready. Health checks and retryable connection initialization are still needed. Kubernetes adds declarative pods, deployments, services, secrets/configuration, probes, resource requests/limits, and rolling updates. It does not automatically make stateful data safe; PostgreSQL storage, backups, migrations, and restore practice remain separate operational work.

Graceful shutdown is part of the image contract. On SIGTERM, the API becomes unready and drains connections; the worker stops claiming work, drains within a deadline, and then closes broker/database resources. If the orchestrator termination grace period is shorter than the drain deadline, the process will be killed before finishing.

### Mid-chapter task: deployment timeline

Draw a timeline from SIGTERM to process exit for API and worker. Mark readiness, new work admission, in-flight completion, and dependency close. Difficulty: Hard. Reference: [shutdown timeline](../../solutions/ch28/tasks/shutdown-timeline.md).

undefined

Create a non-root multi-stage image, local Compose configuration, CI workflow, ignore file, and release checklist. The [project specification](../../solutions/ch28/project/README.md) includes the full tree, responsibilities, milestones, commands, and stretch goals. Docker image build and service integration status must be reported from actual runs; configuration validation alone is not a service test.

## Hands-on deployment walkthrough

### Lab: follow the artifact through a clean build

Work from `solutions/ch28/project`. This reference is a small raw Node API and a signal-aware worker stub so you can isolate deployment mechanics from Nest. Its API checks PostgreSQL; the worker does not consume NATS messages. Compose starts NATS so you can see where a broker fits in the topology. In a Nest service the same image contract applies, but the API entry point bootstraps Nest and must register the framework's shutdown hooks.

| Step          | Inputs                                               | Result                           | What to inspect                                                |
| ------------- | ---------------------------------------------------- | -------------------------------- | -------------------------------------------------------------- |
| Resolve       | `package.json` and `package-lock.json`               | Installed packages from `npm ci` | A manifest/lock mismatch fails rather than rewriting the lock  |
| Compile       | TypeScript, compiler configuration, dev dependencies | `dist/*.js`                      | `.js` entry points exist; Node runs emitted ESM                |
| Assemble      | Base image, emitted JS, production dependencies      | Runnable image                   | No TypeScript compiler is needed to start the process          |
| Configure     | Image and deployment environment                     | Container                        | API gets `DATABASE_URL` at runtime; it cannot start without it |
| Admit traffic | Running container and dependency check               | Ready HTTP endpoint              | `/health` checks the process; `/ready` checks ability to serve |

Read each Dockerfile instruction in order. `WORKDIR` establishes where relative paths resolve. The first `COPY` gives npm only the inputs it needs; the second copy supplies the source after dependency installation. `RUN` executes at image build time. `COPY --from=build` crosses a stage boundary explicitly: it carries emitted files, not the entire build filesystem. `npm ci --omit=dev` installs the locked production dependency graph into the final image. `USER node` changes the runtime identity, and the JSON-array `CMD` lets Node receive signals directly rather than making a shell the entry process. `EXPOSE` documents the port; Compose's `ports` performs the actual publication.

> **Common mistake:** Running `npm ci --omit=dev` before compiling when `tsc` is a development dependency. Install build dependencies in the build stage, then install only runtime dependencies in the final stage. The sample disables lifecycle scripts because its dependency tree does not need them; if you add a native dependency, verify its installation requirements before retaining that flag.

> **Idiomatic way:** Keep `.dockerignore` focused on what must never reach the build context: local secrets, `node_modules`, coverage, and old build artifacts. A subsequent `RUN rm` does not undo an earlier `COPY` into an image layer. In a monorepo, use a context that actually contains the workspace manifests and lockfile needed by the build. This chapter's isolated project already has its own lockfile.

### Lab: prove the local topology before calling it deployable

From `solutions/ch28/project`, run the configuration and integration steps in sequence:

```bash
make verify
docker compose config --quiet
docker compose up --build --wait
curl --fail --silent http://127.0.0.1:3000/health
curl --fail --silent http://127.0.0.1:3000/ready
docker compose exec -T api node -p 'process.getuid() !== 0'
docker compose down
```

Expect the HTTP bodies `{"status":"ok"}` and `{"status":"ready"}`, and `true` for the UID check. These commands require a running Docker daemon for everything after `config`. `config` parses and resolves the document; success says nothing about image availability, PostgreSQL connectivity, or NATS persistence. `up --wait` uses the available container health checks. It does not exercise a JetStream publish or prove that the stub worker can process a job. `down` preserves named volumes by default.

Inside the API container, `postgres:5432` resolves through Compose's network; `localhost` would refer back to the API container. On the host, the published API is reachable through port `3000`. PostgreSQL and NATS do not need host port mappings to be reachable from another service on the same network. `service_healthy` gates initial startup on the configured dependency check; it does not protect later requests from a database restart.

**Failure drill:** With the stack running, run `docker compose stop postgres`, then check both endpoints. Use `curl -i` to see the status codes: the healthy API should still return `200` on `/health`, while `/ready` should return `503` after its database query fails. Use `docker compose start postgres`, wait for recovery, and check `/ready` again. A production probe needs bounded connection and query time; do not mistake a caller-side HTTP deadline for cancellation of an in-flight query.

### From green CI to a safe production rollout

Trace the sample workflow from checkout to audit. `npm ci` prepares the same locked graph for each job. Typecheck catches compiler errors without output, tests exercise observable behavior, lint checks patterns, Prettier checks formatting, and the build proves the deployable JavaScript can be emitted. `npm audit` can fail for an advisory or a registry error; inspect the output before deciding which happened. The workflow under `solutions/ch28/project/.github/workflows/` is a standalone template: GitHub only discovers workflows under the repository root's `.github/workflows/`. When incorporating it into a monorepo, set the commands' working directory and the npm cache dependency path to the lockfile you actually use.

1. **Build once.** After CI, record the commit and immutable registry digest. Use a human-readable tag for discovery but deploy by digest so a tag move cannot change what production pulls.
2. **Promote to staging.** Inject configuration there, exercise a real smoke request, and check readiness, errors, and latency. Record the fallback digest before starting the production rollout.
3. **Roll out in small steps.** Use readiness to limit traffic to initialized instances. Compare request error rates, tail latency, and queue lag against the previous release over a defined observation window. Define who can pause promotion and what threshold triggers it.
4. **Roll back deliberately.** Restore the previous digest only if schema and stored data remain compatible. If the release changed persistent data irreversibly, an older container alone does not restore it; use the planned recovery or roll-forward path.

**Release record example:** `v1.4.0`, commit, image digest, configuration revision, migration ID, staging smoke result, and rollback digest. Keep a changelog with user-facing changes and operator-facing migration notes. For a declared public contract, SemVer uses a patch for compatible fixes, a minor for compatible additions, and a major for incompatible changes. A SemVer label does not itself prove two releases can share the same database during rollout.

### Translate this setup to Kubernetes

| Compose concept        | Kubernetes equivalent                   | Key difference                                                                                |
| ---------------------- | --------------------------------------- | --------------------------------------------------------------------------------------------- |
| One API service        | Deployment and Service                  | Deployment rolls Pods; Service routes to ready endpoints                                      |
| Container health check | Startup, liveness, and readiness probes | Each probe has different failure consequences                                                 |
| Environment values     | ConfigMap and Secret references         | Scope access; changing a value injected into an environment does not update a running process |
| Stop window            | `terminationGracePeriodSeconds`         | Lifecycle hooks and application drain share the termination budget                            |

Use a startup probe when initialization is legitimately slow; until it succeeds, Kubernetes holds off liveness and readiness probes. Use `/health` for liveness when it represents a recoverable-by-restart process failure, and `/ready` for dependency-aware readiness. A failing readiness probe removes a Pod from normal Service endpoints without restarting it. Endpoint propagation is asynchronous: the process still needs to stop accepting new work and finish requests already accepted. Avoid letting a slow shared database trigger a restart storm across otherwise healthy Pods.

For example, if the application bounds its drain to 15 seconds and reserves 5 seconds for closing pools, a 30-second Pod grace period leaves 10 seconds for propagation, hooks, and scheduling variance. Treat those figures as a budget to measure, not universal defaults. A real worker must stop claiming new jobs before draining current work; acknowledge only at its normal durable boundary. The project worker demonstrates the signal and exit path, not durable job processing. Revisit [Chapter 26](26-nest-advanced-topics.md) for redelivery and idempotency.

### Interview questions

1. **Why can `docker compose config` pass when `up` fails?** Configuration validation does not build images, start processes, or run dependency probes.
2. **Why deploy by digest instead of only by a version tag?** A digest identifies content; a tag can be reassigned. A digest ties the running artifact to what passed staging checks.
3. **Why not make PostgreSQL part of liveness?** Restarting the API usually does not repair a shared database outage. Dependency state belongs in readiness when it makes the API unable to serve.
4. **What can prevent a rollback even if the previous image still exists?** An incompatible schema or data change can make the older code unable to operate safely.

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

undefined

- [Node.js Docker best practices](https://github.com/nodejs/docker-node/blob/main/docs/BestPractices.md)
- [Dockerfile reference](https://docs.docker.com/reference/dockerfile/), [Compose](https://docs.docker.com/compose/), and [Docker security](https://docs.docker.com/engine/security/)
- [GitHub Actions for Node.js](https://docs.github.com/en/actions/tutorials/build-and-test-code/nodejs)
- [Kubernetes Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/), [probes](https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/), and [graceful termination](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/)
- [npm ci](https://docs.npmjs.com/cli/commands/npm-ci), [Node package docs](https://nodejs.org/api/packages.html), and the earlier shutdown and health-check chapters
