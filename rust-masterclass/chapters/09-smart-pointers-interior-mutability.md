# Chapter 09 — Smart Pointers and Interior Mutability

## Title and Overview

Smart pointers add ownership behavior beyond a plain reference. `Box` provides heap ownership, `Rc` and `Arc` share ownership, `Weak` points without keeping a value alive, and `RefCell` checks borrowing rules at runtime. `Cell` offers small interior updates, `Cow` can borrow or own depending on need, and `Drop` supports cleanup through RAII. These types solve different problems; choosing deliberately helps prevent cycles, unnecessary allocation, and runtime borrow panics.

## Learning Objectives

After this chapter you can...

- Choose when a value needs `Box`, `Rc`, `Arc`, or `Weak`.
- Explain how strong reference cycles leak and how a `Weak` edge breaks one.
- Use `Cell` and `RefCell` for limited interior mutability.
- Explain runtime borrow checking and use `try_borrow` APIs when conflict is recoverable.
- Use `Cow` to return borrowed data unless an owned transformation is needed.
- Describe `Drop` and RAII as deterministic cleanup at scope exit.
- Build a single-threaded tree with strong child links and weak parent links.

## Concept 1: Heap ownership and shared ownership

`Box<T>` owns one heap allocation and is useful for recursive-sized data or when a value should have a stable indirection. `Rc<T>` lets multiple owners share a value on one thread. `Arc<T>` provides atomic reference counting for shared ownership across threads when the contained value meets the needed thread-safety bounds. Cloning an `Rc` or `Arc` clones the owner handle, not the inner value. `Weak<T>` does not keep the value alive; `upgrade` returns `None` after the last strong owner is gone.

Runnable source mirror: [box_and_sharing.rs](../solutions/ch09/examples/box_and_sharing.rs).

```rust
use std::rc::{Rc, Weak};
use std::sync::Arc;

fn main() {
    let boxed = Box::new(String::from("owned on the heap"));
    println!("boxed={boxed}");

    let shared = Rc::new(String::from("single-thread owner"));
    let weak: Weak<String> = Rc::downgrade(&shared);
    let second_owner = Rc::clone(&shared);
    println!(
        "rc_owners={} weak_alive={}",
        Rc::strong_count(&shared),
        weak.upgrade().is_some()
    );
    drop(shared);
    drop(second_owner);
    println!("weak_after_owners={}", weak.upgrade().is_some());

    let shared_across_threads = Arc::new(vec!["read-only", "shared"]);
    let another_owner = Arc::clone(&shared_across_threads);
    println!(
        "arc_owners={} first={}",
        Arc::strong_count(&shared_across_threads),
        another_owner[0]
    );
}
```

Expected output:

```text
boxed=owned on the heap
rc_owners=2 weak_alive=true
weak_after_owners=false
arc_owners=2 first=read-only
```

The `Rc` weak handle can observe the allocation while a strong owner exists, then fails to upgrade after both strong handles are dropped. In a tree, each parent keeps strong handles to its children, while each child stores a weak parent handle. The reverse edge does not add to the strong count, so the graph has no ownership cycle.

```text
root --strong child ownership--> child
child --Weak parent link-------> root
```

**Why Rust does it this way.** Plain references borrow from an owner, but some structures need multiple independent owners. Reference counting makes that lifetime explicit. `Rc` keeps the common single-thread case lightweight; `Arc` pays for atomic counts when owners cross threads.

> **Common mistakes:** Using `Rc` where a thread-safe owner is required; using `Arc<Mutex<T>>` by reflex when immutable shared data is enough; creating strong parent and child links in both directions; assuming a `Weak` handle keeps an object alive.

> **Idiomatic way:** Start with one clear owner and borrowed references. Add `Box` for indirection, `Rc` or `Arc` only for real shared ownership, and `Weak` for non-owning back-links or observers.

### Mid-chapter Task 1 — Add a weak parent link

Build a root and one child where the child can report its parent without owning it.

- **Requirements:** Use `Rc<RefCell<Node>>` for nodes, keep children in a strong vector, store the parent as `Weak`, and show the root has one strong owner.
- **Example input:** root `workspace`, child `reports`.
- **Example output:** `parent=workspace root_owners=1`.
- **Hint:** Construct a parent link with `Rc::downgrade` and read it with `upgrade`.
- **Difficulty:** Medium.
- **Reference:** [weak_parent.rs](../solutions/ch09/tasks/weak_parent.rs).

## Concept 2: Interior mutability with Cell and RefCell

Ordinary references enforce aliasing at compile time: many shared references or one mutable reference. Interior mutability moves part of that check to runtime behind a shared outer reference. `Cell<T>` replaces or copies small values through `get` and `set`; it does not hand out references into the cell. `RefCell<T>` uses `borrow` and `borrow_mut` to dynamically enforce the same shared-or-exclusive rule. A conflicting `borrow_mut` panics; `try_borrow_mut` returns an error instead. These types are for single-threaded use and do not make a value thread-safe.

Runnable source mirror: [interior_mutability.rs](../solutions/ch09/examples/interior_mutability.rs).

```rust
use std::cell::{Cell, RefCell};

struct ReportCache {
    hits: Cell<u32>,
    recent_ids: RefCell<Vec<String>>,
}

fn main() {
    let cache = ReportCache {
        hits: Cell::new(0),
        recent_ids: RefCell::new(Vec::new()),
    };
    cache.hits.set(cache.hits.get() + 1);
    cache.hits.set(cache.hits.get() + 1);
    cache
        .recent_ids
        .borrow_mut()
        .push(String::from("report-17"));
    println!(
        "hits={} recent={:?}",
        cache.hits.get(),
        cache.recent_ids.borrow()
    );
}
```

Expected output:

```text
hits=2 recent=["report-17"]
```

The outer `cache` binding is not mutable. `Cell` allows the hit count to change through `&self`, while `RefCell` temporarily grants a mutable borrow to push a report ID. The borrow ends at the end of the statement.

**Why Rust does it this way.** Some single-threaded designs need logically internal updates, such as memoization or shared graph nodes. `Cell` and `RefCell` expose that choice in the type and keep runtime checks local to the value.

> **Common mistakes:** Holding a `Ref` guard while trying to call code that borrows the same cell mutably; expecting `RefCell` to make sharing across threads safe; using interior mutability to avoid designing clear ownership.

> **Idiomatic way:** Keep `Ref` and `RefMut` guards short. Prefer ordinary mutable borrowing when possible, `Cell` for copyable values that need replacement, and `RefCell` only when shared ownership and mutation are both required in one thread.

### Mid-chapter Task 2 — Build a shared cache counter

Track cache hits and remembered keys through a shared reference.

- **Requirements:** Use `Cell<u32>` for the hit count and `RefCell<Vec<&'static str>>` for keys; add one key and increment once.
- **Example input:** key `account:17`.
- **Example output:** `hits=1 keys=["account:17"]`.
- **Hint:** `Cell::get` and `Cell::set` update the count without a mutable outer binding.
- **Difficulty:** Easy.
- **Reference:** [shared_cache.rs](../solutions/ch09/tasks/shared_cache.rs).

## Concept 3: Cow, Drop, and RAII

`Cow<'a, B>` is copy-on-write: it can hold a borrowed value or an owned one. It is useful when many inputs already satisfy a requested representation and only some need transformation. A borrowed value avoids allocation; calling `to_mut` or constructing an owned variant creates owned storage. `Drop` runs when an owned value reaches the end of its scope, including on normal early returns. This deterministic cleanup is the foundation of RAII for files, locks, guards, and other resources.

Runnable source mirror: [cow_and_drop.rs](../solutions/ch09/examples/cow_and_drop.rs).

```rust
use std::borrow::Cow;

fn ascii_lowercase_if_needed(label: &str) -> Cow<'_, str> {
    if label.bytes().all(|byte| !byte.is_ascii_uppercase()) {
        Cow::Borrowed(label)
    } else {
        Cow::Owned(label.to_ascii_lowercase())
    }
}

struct Reservation {
    name: &'static str,
}

impl Drop for Reservation {
    fn drop(&mut self) {
        println!("released={}", self.name);
    }
}

fn main() {
    let unchanged = ascii_lowercase_if_needed("invoice");
    let changed = ascii_lowercase_if_needed("INVOICE");
    println!(
        "unchanged={} borrowed={}",
        unchanged,
        matches!(&unchanged, Cow::Borrowed(_))
    );
    println!(
        "changed={} borrowed={}",
        changed,
        matches!(&changed, Cow::Borrowed(_))
    );
    {
        let _reservation = Reservation {
            name: "daily-report",
        };
        println!("reserved=daily-report");
    }
}
```

Expected output:

```text
unchanged=invoice borrowed=true
changed=invoice borrowed=false
reserved=daily-report
released=daily-report
```

The already-lowercase label is borrowed; the uppercase label gets an owned lowercase string. When the inner scope ends, `Reservation::drop` runs even though the code did not call a cleanup function. Real destructors should release resources and avoid panicking.

**Why Rust does it this way.** `Cow` makes the allocation decision explicit in the return type while allowing a borrowed fast path. RAII ties resource lifetime to ownership, so cleanup follows scope and move rules instead of relying on every caller to remember a separate release call.

> **Common mistakes:** Returning `Cow` when every path allocates; assuming `Cow` is always borrowed; implementing `Drop` for work that should be explicit and fallible; panicking inside a destructor.

> **Idiomatic way:** Use `Cow` when the common path can borrow and only some inputs require ownership. Use RAII guards for infallible cleanup, but perform fallible shutdown explicitly before the guard is dropped.

### Mid-chapter Task 3 — Normalize a label with Cow

Return a borrowed label when it is already ASCII lowercase and an owned ASCII-lowercase label otherwise.

- **Requirements:** Return `Cow<'_, str>` and print whether the result is borrowed.
- **Example input:** `ACCOUNT`.
- **Example output:** `label=account borrowed=false`.
- **Hint:** Use `Cow::Borrowed` for the unchanged input and `Cow::Owned` after transformation.
- **Difficulty:** Easy.
- **Reference:** [cow_label.rs](../solutions/ch09/tasks/cow_label.rs).

## Chapter Project — Shared filesystem tree

### Overview and learning goals

Build a small in-memory filesystem tree. A directory strongly owns its child handles, while each node points weakly to its parent. This gives callers a path-up operation without making a reference-count cycle. Node contents use `RefCell` so tree-building helpers can mutate a node through a shared handle, with short and controlled borrow scopes.

### Functional requirements

1. Represent a node as either a directory or a file with a byte size.
2. Store child nodes in a strong `Vec<Rc<RefCell<FsNode>>>`.
3. Store each parent link as `Weak<RefCell<FsNode>>`; roots have no parent.
4. Add directory and file nodes by name, rejecting empty names, slashes, duplicate siblings, and children beneath files.
5. Expose child names, parent name, node kind, and a root-relative path.
6. Build a sample `workspace/reports/daily.csv` tree and print its child list and file metadata.

### Non-functional requirements

- Standard library only and edition 2024.
- Keep node fields private and return owned child-name strings instead of references tied to `RefCell` guards.
- Keep borrow scopes short and do not hold `Ref` or `RefMut` guards across recursive calls.
- Use `Weak` for parent links so the tree does not leak through strong cycles.
- Test ownership counts, paths, invalid names, duplicate names, and file-parent rejection.

### File structure

```text
filesystem-tree/
├── Cargo.toml
├── README.md
├── src/
│   ├── lib.rs
│   └── main.rs
└── tests/
    └── tree.rs
```

### File-by-file description

- `Cargo.toml`: declares the `filesystem-tree` edition-2024 package with no dependencies; must not claim an unverified course MSRV.
- `README.md`: explains strong child ownership and weak parent links and gives commands/output; must not describe `Rc` as thread-safe.
- `src/lib.rs`: defines `NodeHandle = Rc<RefCell<FsNode>>`, `NodeKind`, `FsNode::{name(&self) -> &str, kind(&self) -> NodeKind}`, `TreeError`, `root(impl Into<String>) -> Result<NodeHandle, TreeError>`, `add_directory(&NodeHandle, impl Into<String>) -> Result<NodeHandle, TreeError>`, `add_file(&NodeHandle, impl Into<String>, u64) -> Result<NodeHandle, TreeError>`, `child_names(&NodeHandle) -> Vec<String>`, `parent_name(&NodeHandle) -> Option<String>`, and `path(&NodeHandle) -> String`; must not print or expose `RefCell` guards.
- `src/main.rs`: defines `run() -> Result<(), Box<dyn Error>>` and `main() -> ExitCode`, constructs and displays the example tree; must not implement tree mutation or path traversal itself.
- `tests/tree.rs`: tests weak-parent ownership, paths, listing, duplicate and invalid names, and non-directory parents; must not depend on private fields.

### Step-by-step build guide

1. Define `NodeKind` and the private `FsNode` fields.
2. Create a `NodeHandle` alias and a root constructor with `Weak::new` as its parent.
3. Write one private `add_node` helper that validates names and checks the parent kind.
4. Make each child store `Rc::downgrade(parent)` and append its strong handle to the parent’s child vector.
5. Implement `child_names` with cloned strings and `parent_name` with `Weak::upgrade`.
6. Build `path` by cloning one name and upgrading one weak parent per loop, dropping each borrow before continuing.
7. Add focused tests for cycle prevention and invalid operations.
8. Keep sample construction and output in the binary.

### Acceptance criteria

From `solutions/ch09/project`, run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. All three integration tests pass. Run `cargo run` and confirm:

```text
tree_children=["reports"]
file_path=/workspace/reports/daily.csv parent=reports size_bytes=640
```

After creating a child, the root still has one strong owner from the caller’s root handle; the child’s parent pointer is weak.

### Stretch goals

- Add a rename operation that rejects collisions without exposing mutable node borrows.
- Add recursive display with indentation and stable child insertion order.
- Add a file-size total for a directory tree using a checked recursive traversal.

Reference solution: [solutions/ch09/project](../solutions/ch09/project/).

## Recap

- `Box` adds heap indirection with one owner; `Rc` and `Arc` share ownership.
- `Weak` observes a shared allocation without keeping it alive.
- Strong cycles prevent reference counts from reaching zero; weak back-links break cycles.
- `Cell` replaces copyable values, while `RefCell` dynamically checks borrows.
- Runtime borrow conflicts can panic; `try_borrow` methods make conflict recoverable.
- `Cow` can borrow on the common path and allocate only when a change is needed.
- `Drop` and RAII tie cleanup to scope and ownership.
- `Rc<RefCell<T>>` is single-threaded shared mutable ownership and should be used deliberately.

## Self-check quiz

1. Why does a child’s parent link usually use `Weak` in a tree?
2. What is the difference between `Cell` and `RefCell`?
3. What happens if `borrow_mut` conflicts with a live `Ref` guard?
4. When can `Cow` avoid an allocation?
5. When does a value’s `Drop` implementation run?

<details>
<summary>Answers</summary>

1. It allows the child to reach the parent without keeping the parent alive and forming a strong cycle.
2. `Cell` provides get/set-style interior updates without references; `RefCell` grants runtime-checked borrow guards.
3. `borrow_mut` panics; `try_borrow_mut` returns an error instead.
4. When the input already has the requested representation and the value can stay borrowed.
5. When its owned value is dropped, commonly at the end of its scope or when its owner is dropped.

</details>

## Further reading

- [The Rust Book: Smart Pointers](https://doc.rust-lang.org/book/ch15-00-smart-pointers.html)
- [Rust by Example: Box, Rc, and RefCell](https://doc.rust-lang.org/rust-by-example/std/box.html)
- [Rust standard library: `Box`](https://doc.rust-lang.org/std/boxed/struct.Box.html), [`Rc`](https://doc.rust-lang.org/std/rc/struct.Rc.html), [`Arc`](https://doc.rust-lang.org/std/sync/struct.Arc.html), [`RefCell`](https://doc.rust-lang.org/std/cell/struct.RefCell.html), and [`Cow`](https://doc.rust-lang.org/std/borrow/enum.Cow.html)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/) and [Rust Design Patterns](https://rust-unofficial.github.io/patterns/)
- [The Rustonomicon](https://doc.rust-lang.org/nomicon/) for unsafe pointer internals and advanced ownership details
