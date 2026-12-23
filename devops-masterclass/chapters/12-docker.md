# Chapter 12 - Docker fundamentals

## Objectives and prerequisites

Build, run, inspect, and remove a container; explain image layers, registry, network, and volume. Prerequisite: Chapters 0-11. Docker packages a process and dependencies; an image is a read-only template; a container is a running instance; a registry stores images.

## Problem, analogy, concept, internals

Environment differences cause inconsistent runs. Analogy: an image is a sealed shipping crate; a container is the opened crate running at a destination. Docker uses a daemon, namespaces, cgroups, layers, and a virtual network to isolate and limit processes.

```mermaid
flowchart LR
  Dockerfile --> Build[image layers]
  Build --> Registry
  Registry --> Run[container]
  Run --> Port[host port]
```

Use Docker for reproducible packaging and local isolation; do not treat a container as a VM or store important data only in its writable layer. Trade-off: portability and speed versus kernel sharing and image hygiene.

## Worked example

```bash
docker build -t notes-api:dev app
docker image inspect notes-api:dev --format '{{.Config.User}}'
docker run --rm -p 8000:8000 -e DATABASE_URL=postgresql://invalid app-notes
```

Expected: build output, user `10001`, and a container that cannot reach the invalid database. The commands were not run here because Docker is unavailable.

### Task 12.1 (10 minutes): layers

Explain why dependency installation should precede application copy in the Dockerfile. Success: cache behavior is described.

<details><summary>Solution</summary>Stable requirements can reuse a cached layer when source code changes; copying source first would invalidate dependency installation on every edit.</details>

### Task 12.2 (15 minutes): port mapping

Explain `-p 8000:8000`. Success: host and container sides are identified.

<details><summary>Solution</summary>Host port 8000 forwards to container port 8000. It does not make a database public unless that port is separately published.</details>

### Task 12.3 (10 minutes): image inspection

Inspect user, command, exposed port, and size. Success: four values are recorded.

<details><summary>Solution</summary>Use `docker image inspect` and `docker image ls`; inspect is metadata, not a security scan.</details>

## Break it and fix it

Run a container with a wrong command, inspect `docker logs`, correct the command, and remove it. Do not leave failed containers accumulating.

## Common mistakes, cheat sheet, interview

Do not use `latest` for release identity, run root unnecessarily, or put secrets in layers. `build` creates; `run` starts; `exec` enters; `logs` reads; `rm` removes; registry stores. Images are immutable references; writable container state is disposable.

## Project

Build the Notes API image, inspect its user, run it with a test database, and document image size and port contract.

Verification: non-root user; deterministic tag; logs available; container removed after lab.
