# Pricing CLI reference

Run `cargo run -p pricing-cli -- 10000 500 800 25`. The result is `subtotal=10000 discount=500 tax=760 fee=25 total=10285`. Rates are basis points; each rate product is rounded down before the next step. Run `cargo test -p pricing-cli` for unit and CLI tests.
