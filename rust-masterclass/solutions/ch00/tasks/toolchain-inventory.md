# Reference: toolchain inventory

Record `rustup toolchain list`, `rustc --version`, `cargo --version`, `rustup component list --installed`, and `rustc -vV`. Separately record a crates.io request, `docker info`, and PostgreSQL availability (`pg_isready`, `postgres --version`, and a safe `DATABASE_URL` connection check if configured). For this environment, Rust/Cargo are 1.100.1, crates.io DNS failed, Docker daemon access was denied, and PostgreSQL tools were absent. Mark those service checks unavailable.

