# Transaction categorizer reference

Run `cargo run -p transaction-categorizer` for a deterministic sample report. Amounts are signed integer minor units; negative entries represent refunds. The library aggregates with checked arithmetic and `BTreeMap` ordering. Run `cargo test -p transaction-categorizer`.
