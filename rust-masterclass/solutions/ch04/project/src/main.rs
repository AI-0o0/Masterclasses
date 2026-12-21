use inventory_manager::{Inventory, InventoryError, ItemStatus, Sku};
use std::process::ExitCode;

fn run_demo() -> Result<(), InventoryError> {
    let lamp_sku = Sku::parse("SKU-17").ok_or(InventoryError::InvalidSku)?;
    let hub_sku = Sku::parse("SKU-22").ok_or(InventoryError::InvalidSku)?;
    let mut inventory = Inventory::new();
    inventory.add_item(lamp_sku.clone(), String::from("LED Lamp"), 10)?;
    inventory.receive(&lamp_sku, 5)?;
    inventory.sell(&lamp_sku, 6)?;
    inventory.add_item(hub_sku.clone(), String::from("USB Hub"), 0)?;
    inventory.discontinue(&hub_sku)?;

    for item in inventory.items() {
        let status = match item.status() {
            ItemStatus::Active => "Active",
            ItemStatus::Discontinued => "Discontinued",
        };
        println!(
            "sku={} name={} quantity={} status={status}",
            item.sku().as_str(),
            item.name(),
            item.quantity()
        );
    }
    Ok(())
}

fn main() -> ExitCode {
    match run_demo() {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("inventory demo failed: {error:?}");
            ExitCode::FAILURE
        }
    }
}
