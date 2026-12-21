use inventory_manager::{Inventory, InventoryError, ItemStatus, Sku};

fn sku(input: &str) -> Sku {
    Sku::parse(input).expect("test SKU must satisfy the documented format")
}

#[test]
fn receiving_and_selling_update_stock() {
    let item_sku = sku("SKU-17");
    let mut inventory = Inventory::new();
    inventory
        .add_item(item_sku.clone(), String::from("LED Lamp"), 10)
        .expect("valid item should be added");
    assert_eq!(inventory.receive(&item_sku, 5), Ok(15));
    assert_eq!(inventory.sell(&item_sku, 6), Ok(9));
}

#[test]
fn invalid_and_duplicate_items_are_rejected() {
    assert!(Sku::parse("sku 17").is_none());
    let item_sku = sku("SKU-17");
    let mut inventory = Inventory::new();
    assert_eq!(
        inventory.add_item(item_sku.clone(), String::from("  "), 1),
        Err(InventoryError::EmptyName)
    );
    inventory
        .add_item(item_sku.clone(), String::from("LED Lamp"), 1)
        .expect("first item should be added");
    assert_eq!(
        inventory.add_item(item_sku, String::from("Duplicate"), 1),
        Err(InventoryError::DuplicateSku)
    );
}

#[test]
fn quantity_boundaries_and_discontinued_state_are_enforced() {
    let item_sku = sku("SKU-17");
    let mut inventory = Inventory::new();
    inventory
        .add_item(item_sku.clone(), String::from("LED Lamp"), u32::MAX)
        .expect("valid item should be added");
    assert_eq!(
        inventory.receive(&item_sku, 1),
        Err(InventoryError::QuantityOverflow)
    );
    assert_eq!(inventory.sell(&item_sku, u32::MAX - 1), Ok(1));
    assert_eq!(
        inventory.sell(&item_sku, 2),
        Err(InventoryError::InsufficientStock)
    );
    inventory
        .discontinue(&item_sku)
        .expect("existing item can be discontinued");
    assert_eq!(
        inventory.sell(&item_sku, 1),
        Err(InventoryError::Discontinued)
    );
    assert_eq!(inventory.items()[0].status(), ItemStatus::Discontinued);
}
