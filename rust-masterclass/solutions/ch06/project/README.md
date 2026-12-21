# Payment strategy library

Build a small library that compares payment processor fees without binding its API to one concrete processor. Amounts use positive integer minor units. A card fee is 2% rounded down to a minor unit; a wallet fee is 1% rounded down.

## Commands

From this directory, run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. Run `cargo run` for the sample quotes.

## Expected sample

```text
card amount=5000 fee=100 total=5100
wallet amount=5000 fee=50 total=5050
```

The library rejects zero and negative amounts. It returns an error if adding the fee to the principal overflows `u64`.
