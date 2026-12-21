# Shared filesystem tree

Build directories and files as `Rc<RefCell<FsNode>>` handles. Parent pointers are `Weak`, so a child can find its parent without keeping the whole tree alive through a strong reference cycle.

From this directory, run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. Run `cargo run` for the sample.

Expected output:

```text
tree_children=["reports"]
file_path=/workspace/reports/daily.csv parent=reports size_bytes=640
```
