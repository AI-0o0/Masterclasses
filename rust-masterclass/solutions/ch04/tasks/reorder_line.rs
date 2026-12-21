#[derive(Debug)]
struct ReorderLine {
    sku: String,
    on_hand: u32,
    reorder_at: u32,
}
struct BatchId(u32);
impl ReorderLine {
    fn needs_reorder(&self) -> bool {
        self.on_hand <= self.reorder_at
    }
    fn receive(&mut self, units: u32) -> Option<u32> {
        self.on_hand = self.on_hand.checked_add(units)?;
        Some(self.on_hand)
    }
}
fn main() {
    let batch = BatchId(42);
    let mut line = ReorderLine {
        sku: String::from("SKU-17"),
        on_hand: 4,
        reorder_at: 5,
    };
    println!("sku={} reorder={}", line.sku, line.needs_reorder());
    println!("received={:?}", line.receive(6));
    println!("batch={} on_hand={}", batch.0, line.on_hand);
}
