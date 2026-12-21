# Reference: manifest reading

`[package]` contains the package name and version. `edition` selects the Rust edition. `rust-version`, when established, declares the minimum compiler. Cargo infers the conventional `src/main.rs` or `src/lib.rs` targets unless targets are explicitly declared. `[dependencies]` lists external packages. `[features]` declares package features and may enable optional dependencies or dependency features. Do not infer an MSRV from edition or local compiler alone.

