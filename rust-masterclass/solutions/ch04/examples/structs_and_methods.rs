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
