# Ledgerly reference workspace

This directory is the capstone implementation target. The complete requirements, schema, sequence diagram, file responsibilities, milestones, tasks, and acceptance checklist are in chapters/23-ledgerly-capstone.md. The dependency-backed implementation is written, unverified in this environment because crates.io, Docker, PostgreSQL, and NATS are unavailable.

Expected top-level files are Cargo.toml, Cargo.lock, rust-toolchain.toml, Dockerfile, docker-compose.yml, Makefile, deny.toml, openapi.yaml, migrations/, crates/, sqlx-data.json, and docs/. Create them in milestone order and do not mark a milestone complete until its commands and services actually run.
