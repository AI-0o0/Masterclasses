# Inventory manager reference

Run `cargo run -p inventory-manager` for the sample receiving, selling, and discontinuation flow. The library uses a validated `Sku` newtype and an `ItemStatus` enum; invalid operations return `InventoryError`. Run `cargo test -p inventory-manager` for state and boundary tests.
