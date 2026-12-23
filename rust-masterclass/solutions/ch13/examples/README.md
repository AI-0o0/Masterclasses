# Chapter 13 example verification

future_poll is a standard-library example in the root workspace.
read_poll is a task binary in the same package.

The six Tokio examples and bounded_workers are in the separate
tokio/Cargo.toml workspace. Both example workspaces passed formatting, Clippy,
tests, and the documented sample runs on Rust 1.100.1. The separate lockfile
pins Tokio 1.44.2 and futures-util 0.3.31. This does not set a global course MSRV.
