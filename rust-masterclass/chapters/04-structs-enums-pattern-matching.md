# Chapter 04 — Structs, Enums, and Pattern Matching

## Title and Overview

Structs group related data under one name; enums describe alternatives that cannot all be true at once. Methods attach behavior to domain values, and pattern matching makes callers account for each meaningful state. These tools turn informal conventions into types that make payment and inventory code easier to review and harder to misuse.

## Learning Objectives

After this chapter you can...

- Define named-field, tuple, and unit structs.
- Distinguish associated functions from methods using `self`, `&self`, and `&mut self`.
- Model alternatives and data-bearing states with enums.
- Use `Option` and `Result` to express absence and fallible operations.
- Destructure enum data and use match guards while keeping matches exhaustive.
- Use newtypes and private fields to make invalid values harder to construct.

## Concept 1: Structs and methods

A struct gives a collection of fields one domain name. Named structs make fields self-documenting; tuple structs wrap a value when its position or type gives it meaning; unit structs carry no fields and can act as marker values. An `impl` block defines associated functions and methods. `StockItem::new` is an associated function because it has no `self` parameter. `sku` borrows with `&self`, `receive` mutates with `&mut self`, and `into_sku` consumes the item with `self`.

Runnable source mirror: [structs_and_methods.rs](../solutions/ch04/examples/structs_and_methods.rs).

```rust
#[derive(Debug)]
struct StockItem {
    sku: String,
    quantity: u32,
}
struct WarehouseId(u16);
struct InventoryAudit;
impl StockItem {
    fn new(sku: String, quantity: u32) -> Self {
        Self { sku, quantity }
    }
    fn sku(&self) -> &str {
        &self.sku
    }
    fn quantity(&self) -> u32 {
        self.quantity
    }
    fn receive(&mut self, units: u32) -> Option<u32> {
        self.quantity = self.quantity.checked_add(units)?;
        Some(self.quantity)
    }
    fn into_sku(self) -> String {
        self.sku
    }
}
fn main() {
    let warehouse = WarehouseId(7);
    let _audit = InventoryAudit;
    let mut item = StockItem::new(String::from("SKU-17"), 8);
    println!("sku={} qty={}", item.sku(), item.quantity());
    println!("received={:?}", item.receive(3));
    println!("warehouse={} qty={}", warehouse.0, item.quantity());
    println!("export={}", item.into_sku());
}
```

Expected output:

```text
sku=SKU-17 qty=8
received=Some(11)
warehouse=7 qty=11
export=SKU-17
```

`receive` uses checked arithmetic. If adding the units would overflow, `?` returns `None` before changing the field. `into_sku(self)` consumes the item, so its fields cannot be used afterward.

**Why Rust does it this way.** Methods keep behavior beside the data it operates on, while the receiver makes the access contract visible: read, mutate, or consume. Rust does not require classes or inheritance for this organization.

> **Common mistakes:** Confusing `Self::new(...)` with a method call; using `&mut self` for a read-only operation; assuming a method taking `self` leaves the original value usable.

> **Idiomatic way:** Use `&self` for observation, `&mut self` for controlled mutation, and `self` when the operation should consume the value. Keep fields private when callers must preserve an invariant.

### Mid-chapter Task 1 — Reorder line

Represent a stock line with a SKU, on-hand count, and reorder threshold. Add methods that report whether a reorder is needed and receive units with checked arithmetic.

- **Requirements:** Include a named struct and a tuple struct for the batch identifier; receiving overflow must return `None` without changing stock.
- **Example input:** SKU-17 has 4 units and reorder threshold 5; receive 6 units.
- **Example output:** `sku=SKU-17 reorder=true`, then `received=Some(10)` and `batch=42 on_hand=10`.
- **Hint:** Use `checked_add` and make the state-changing method take `&mut self`.
- **Difficulty:** Easy.
- **Reference:** [reorder_line.rs](../solutions/ch04/tasks/reorder_line.rs).

## Concept 2: Enums, `Option`, and `Result`

An enum defines a closed set of variants. Variants may carry different data, so a captured payment can hold a receipt and an amount while a failed payment holds a reason. `Option<T>` expresses a value that may be absent. `Result<T, E>` expresses success or a failure value. Neither is a null pointer: each is an enum whose alternatives the type system can inspect.

Runnable source mirror: [payment_enum.rs](../solutions/ch04/examples/payment_enum.rs).

```rust
#[derive(Debug)]
enum PaymentState {
    Created,
    Authorized { authorization_code: String },
    Captured { receipt: String, amount_minor: u64 },
    Failed { reason: String },
}
fn parse_amount(input: &str) -> Result<u64, std::num::ParseIntError> {
    input.parse()
}
fn main() {
    let payment = PaymentState::Captured {
        receipt: String::from("rcpt-204"),
        amount_minor: 2_450,
    };
    println!("payment={payment:?}");
    let summary = match &payment {
        PaymentState::Created => String::from("created"),
        PaymentState::Authorized { authorization_code } => {
            format!("authorized {authorization_code}")
        }
        PaymentState::Captured {
            receipt,
            amount_minor,
        } => format!("captured {receipt} amount={amount_minor}"),
        PaymentState::Failed { reason } => format!("failed {reason}"),
    };
    println!("summary={summary}");
    let missing_authorization: Option<&str> = match &payment {
        PaymentState::Authorized { authorization_code } => Some(authorization_code),
        _ => None,
    };
    println!("authorization={missing_authorization:?}");
    println!("parsed={:?}", parse_amount("2450"));
    let _created = PaymentState::Created;
    let _authorized = PaymentState::Authorized {
        authorization_code: String::from("auth-9"),
    };
    let _failed = PaymentState::Failed {
        reason: String::from("issuer unavailable"),
    };
}
```

Expected output:

```text
payment=Captured { receipt: "rcpt-204", amount_minor: 2450 }
summary=captured rcpt-204 amount=2450
authorization=None
parsed=Ok(2450)
```

Use an enum when a value must be in exactly one of several states. A boolean pair such as `is_captured` and `is_failed` can accidentally allow both flags to be true; an enum cannot represent that combination.

**Why Rust does it this way.** The variant and its payload travel together. Callers must inspect the state rather than guess which fields are meaningful. `Option` and `Result` make absence and failure explicit in a function signature.

> **Common mistakes:** Treating `None` as exceptional when it is an ordinary absence; discarding `Err`; keeping several booleans for mutually exclusive states.

> **Idiomatic way:** Put state-specific data on the enum variant that owns it. Use `Option` for expected absence and `Result` when the caller needs an error reason.

### Mid-chapter Task 2 — Approve a pending payment

Model pending, approved, and rejected payment states. Approval should transition only a pending payment and preserve any non-pending state as an error value.

- **Requirements:** Approved carries a payment reference; rejected carries a reason; implement `approve` using `Result`.
- **Example input:** Pending with reference pay-18; then attempt to approve a rejected payment.
- **Example output:** `approved=Ok(Approved { reference: "pay-18" })` and `rejected_again=Err(Rejected { reason: "risk review" })`.
- **Hint:** Match by value so the returned `Result` can own the original state.
- **Difficulty:** Medium.
- **Reference:** [payment_transition.rs](../solutions/ch04/tasks/payment_transition.rs).

## Concept 3: Destructuring, guards, and exhaustive matching

`match` examines an enum variant and can bind its fields. A guard adds a condition to an arm. Rust checks that the arms cover every possible case, including data-bearing variants; a wildcard is useful only when intentionally grouping cases. `if let` is concise when one pattern matters, while `let else` handles a required pattern and exits the current scope when it does not match.

Runnable source mirror: [match_states.rs](../solutions/ch04/examples/match_states.rs).

```rust
enum TransferReview {
    Authorized { amount_minor: u64 },
    Captured { receipt: String },
    Declined { reason: String },
}
fn describe(review: &TransferReview) -> String {
    match review {
        TransferReview::Authorized { amount_minor } if *amount_minor > 100_000 => {
            format!("manual review: {amount_minor}")
        }
        TransferReview::Authorized { amount_minor } => {
            format!("authorized: {amount_minor}")
        }
        TransferReview::Captured { receipt } => format!("captured: {receipt}"),
        TransferReview::Declined { reason } => format!("declined: {reason}"),
    }
}
fn main() {
    let reviews = [
        TransferReview::Authorized {
            amount_minor: 25_000,
        },
        TransferReview::Authorized {
            amount_minor: 250_000,
        },
        TransferReview::Captured {
            receipt: String::from("rcpt-204"),
        },
        TransferReview::Declined {
            reason: String::from("limit exceeded"),
        },
    ];
    for review in &reviews {
        println!("{}", describe(review));
    }
}
```

Expected output:

```text
authorized: 25000
manual review: 250000
captured: rcpt-204
declined: limit exceeded
```

The first `Authorized` arm handles amounts over the threshold; the next arm handles the remaining authorized values. The arms are ordered, so a broad arm placed first would make a later guarded arm unreachable.

This diagnostic was captured by compiling a deliberately incomplete match with rustc 1.100.1. The intentionally invalid source is not a build target.

```text
error[E0004]: non-exhaustive patterns: `TransferStatus::Rejected` not covered
  --> /tmp/rust-masterclass-non-exhaustive.rs:7:11
   |
 7 |     match status {
   |           ^^^^^^ pattern `TransferStatus::Rejected` not covered
   |
note: `TransferStatus` defined here
  --> /tmp/rust-masterclass-non-exhaustive.rs:1:6
   |
 1 | enum TransferStatus {
   |      ^^^^^^^^^^^^^^
...
 4 |     Rejected,
   |     -------- not covered
   = note: the matched value is of type `TransferStatus`
help: ensure that all possible cases are being handled by adding a match arm with a wildcard pattern or an explicit pattern as shown
   |
 9 ~         TransferStatus::Settled => "settled",
10 ~         TransferStatus::Rejected => todo!(),
   |

error: aborting due to 1 previous error
```

The important part is `E0004` plus the uncovered variant. Add an explicit arm that makes a domain decision; do not copy `todo!()` into production logic.

**Why Rust does it this way.** Exhaustiveness makes a newly added state visible at every decision point. In payment code, a newly introduced state should not silently follow an accidental default branch.

> **Common mistakes:** Adding `_ => {}` to make the compiler quiet; placing a broad arm before a guarded arm; matching only on a variant name and ignoring the payload.

> **Idiomatic way:** Match every meaningful state explicitly. Use `if let` for one expected shape and `let else` when an unexpected shape should return or continue early.

### Mid-chapter Task 3 — Review transfer outcomes

Write a review function that classifies authorized, captured, and declined outcomes using destructuring and guards.

- **Requirements:** Keep the match exhaustive; apply a large-amount rule before the general authorized arm and check receipt prefixes.
- **Example input:** Authorized 7,500 and 75,000; captured receipt rcpt-55; a declined transfer with a reason.
- **Example output:** `authorized`, `manual-review`, `captured`, `declined`.
- **Hint:** Match a data-bearing variant twice: first with a guard, then without one.
- **Difficulty:** Medium.
- **Reference:** [review_transfer.rs](../solutions/ch04/tasks/review_transfer.rs).

## Concept 4: Newtypes and making invalid states harder to express

A newtype is a tuple struct around one existing type. It can give a primitive a domain meaning and hide construction behind validation. Here, `PositiveQuantity` wraps `NonZeroU32`, so a successfully constructed quantity cannot be zero. `StockCode` owns a validated string, and its private field prevents callers from bypassing the parser.

Runnable source mirror: [newtype_invariant.rs](../solutions/ch04/examples/newtype_invariant.rs).

```rust
use std::num::NonZeroU32;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
struct PositiveQuantity(NonZeroU32);
impl PositiveQuantity {
    fn new(value: u32) -> Option<Self> {
        NonZeroU32::new(value).map(Self)
    }
    fn get(self) -> u32 {
        self.0.get()
    }
}
#[derive(Debug, PartialEq, Eq)]
struct StockCode(String);
impl StockCode {
    fn parse(input: &str) -> Option<Self> {
        let valid = !input.is_empty()
            && input
                .bytes()
                .all(|byte| byte.is_ascii_uppercase() || byte.is_ascii_digit() || byte == b'-');
        valid.then(|| Self(input.to_owned()))
    }
}
fn main() {
    let quantity = PositiveQuantity::new(3);
    let stock_code = StockCode::parse("SKU-17");
    println!("quantity={:?}", quantity.map(PositiveQuantity::get));
    println!("invalid_zero={:?}", PositiveQuantity::new(0));
    println!("stock_code={stock_code:?}");
    println!("invalid_code={:?}", StockCode::parse("sku 17"));
}
```

Expected output:

```text
quantity=Some(3)
invalid_zero=None
stock_code=Some(StockCode("SKU-17"))
invalid_code=None
```

`Option` here is a compact validation result because invalid input has no additional explanation. A larger API can return a domain error enum when the caller needs to distinguish why validation failed.

**Why Rust does it this way.** Newtypes are zero-cost wrappers in ordinary optimized code, but they are distinct types to the compiler. A `PositiveQuantity` cannot be passed where an arbitrary `u32` is expected without an explicit conversion.

> **Common mistakes:** Exposing a newtype's field and letting callers skip validation; using unrelated primitive values interchangeably; creating a wrapper that adds no invariant or domain meaning.

> **Idiomatic way:** Put validation at the construction boundary and keep the representation private when the invariant matters. Derive traits only when their semantics make sense for the wrapped value.

## Chapter Project — Inventory manager

### Overview and learning goals

Build an in-memory inventory library and a small demonstration binary. Use structs for products and inventory, an enum for active/discontinued state, and a validated SKU newtype. The project applies ownership, methods, `Option`, `Result`, and exhaustive matching from earlier chapters.

### Functional requirements

1. Parse a SKU that is non-empty and contains only uppercase ASCII letters, digits, and hyphens.
2. Add an item with a unique SKU and non-blank name.
3. Receive positive units using checked addition; return a clear error on overflow.
4. Sell positive units only when the item is active and stock is sufficient.
5. Mark an existing item discontinued; reject later receiving and selling for it.
6. Expose a read-only item slice for listing and print the sample inventory in the binary.

### Non-functional requirements

- Standard library only; never panic on ordinary invalid input or stock boundaries.
- Keep inventory fields private and mutation behind methods.
- Keep checked operations in the library, separate from output in the binary.
- Unit or integration tests cover duplicates, invalid names/SKUs, overflow, insufficient stock, and discontinued items.
- The reference binary demonstrates a deterministic in-memory workflow; persistence is out of scope for this chapter.

### File structure

```text
inventory-manager/
├── Cargo.toml
├── README.md
├── src/
│   ├── lib.rs
│   ├── inventory.rs
│   └── main.rs
└── tests/
    └── inventory.rs
```

### File-by-file description

- `Cargo.toml`: declares the edition 2024 package and no dependencies; must not claim an unverified course MSRV.
- `README.md`: documents the demo and invariants; must not claim the in-memory inventory persists between runs.
- `src/lib.rs`: declares the private `inventory` module and re-exports `Inventory`, `InventoryError`, `Item`, `ItemStatus`, and `Sku`; must not parse arguments or print.
- `src/inventory.rs`: defines `Sku::parse(&str) -> Option<Sku>`, `Sku::as_str(&self) -> &str`, `ItemStatus`, `Item::new(sku: Sku, name: String, quantity: u32) -> Self`, and `Item::{sku(&self) -> &Sku, name(&self) -> &str, quantity(&self) -> u32, status(&self) -> ItemStatus}`; it also defines `InventoryError` and `Inventory::{new() -> Self, add_item(&mut self, sku: Sku, name: String, opening_quantity: u32) -> Result<(), InventoryError>, receive(&mut self, sku: &Sku, units: u32) -> Result<u32, InventoryError>, sell(&mut self, sku: &Sku, units: u32) -> Result<u32, InventoryError>, discontinue(&mut self, sku: &Sku) -> Result<(), InventoryError>, items(&self) -> &[Item]}` plus private `find_mut(&mut self, sku: &Sku) -> Result<&mut Item, InventoryError>`; must not read environment variables or write stdout.
- `src/main.rs`: defines `run_demo() -> Result<(), InventoryError>` and `main() -> ExitCode`; must not duplicate inventory rules.
- `tests/inventory.rs`: defines `sku(input: &str) -> Sku` plus `#[test]` functions `receiving_and_selling_update_stock()`, `invalid_and_duplicate_items_are_rejected()`, and `quantity_boundaries_and_discontinued_state_are_enforced()`; must not depend on randomized iteration order or external services.

### Step-by-step build guide

1. Define `Sku` as a tuple newtype with a parser and a private string field.
2. Define `ItemStatus` as `Active` or `Discontinued`, and keep item fields private.
3. Define a domain error enum for invalid SKU/name, duplicate or unknown SKU, invalid quantity, overflow, insufficient stock, and discontinued state.
4. Build `Inventory` around a `Vec<Item>`; implement `add_item` with an owned `String` name and lookup without exposing mutable storage.
5. Implement receive and sell operations, checking quantity and state before mutation.
6. Implement discontinuation and expose `items(&self) -> &[Item]`.
7. Add a demo binary that handles its `Result` at the process boundary.
8. Test valid flows, rejected transitions, duplicate keys, and arithmetic boundaries.
9. Run the acceptance commands and compare the sample output.

### Acceptance criteria

Run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test` from `solutions/ch04/project`. All tests pass. `cargo run -p inventory-manager` from the course root prints:

```text
sku=SKU-17 name=LED Lamp quantity=9 status=Active
sku=SKU-22 name=USB Hub quantity=0 status=Discontinued
```

Invalid SKU/name, duplicate SKU, zero movement, overflow, insufficient stock, and operations on discontinued inventory return errors without panicking or partially changing quantity.

### Stretch goals

- Add a `Reserved` state with an explicit transition back to active stock.
- Add a safe rename operation that rejects blank product names.
- Support a sorted report by SKU and verify its output with multiple insertion orders.

Reference solution: [solutions/ch04/project](../solutions/ch04/project/).

## Recap

- Structs group related fields; tuple and unit structs express other useful shapes.
- Associated functions have no receiver; methods declare whether they borrow, mutate, or consume `self`.
- Enums model one-of-many states and can store variant-specific data.
- `Option` represents absence; `Result` carries success or an error.
- Pattern matches can destructure fields and use guards.
- Exhaustive matching makes new enum variants visible at decision sites.
- Newtypes give primitives domain meaning and can protect invariants.

## Self-check quiz

1. What is the difference between an associated function and a method?
2. When should a method take `&mut self` instead of `&self`?
3. What does `Option<T>` communicate that a plain `T` does not?
4. Why can a match guard require a later arm for the same enum variant?
5. How does a private newtype field help protect an invariant?

<details>
<summary>Answers</summary>

1. An associated function has no receiver; a method has a receiver such as `self`, `&self`, or `&mut self`.
2. When the operation must mutate the value behind the receiver.
3. The value may be absent, and the caller must account for that case.
4. The guard covers only values satisfying its condition; the unguarded remainder still needs handling.
5. Callers must use the validated constructor instead of constructing an invalid inner value directly.

</details>

## Further reading

- [The Rust Book: Defining and Instantiating Structs](https://doc.rust-lang.org/book/ch05-01-defining-structs.html)
- [The Rust Book: Enums and Pattern Matching](https://doc.rust-lang.org/book/ch06-00-enums.html)
- [Rust by Example: Structs](https://doc.rust-lang.org/rust-by-example/custom_types/structs.html) and [Enums](https://doc.rust-lang.org/rust-by-example/custom_types/enum.html)
- [Rust by Example: `match`](https://doc.rust-lang.org/rust-by-example/flow_control/match.html)
- [Rust standard library: `Option`](https://doc.rust-lang.org/std/option/) and [`Result`](https://doc.rust-lang.org/std/result/)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
- [Rust Design Patterns: Newtype](https://rust-unofficial.github.io/patterns/patterns/behavioural/newtype.html)

