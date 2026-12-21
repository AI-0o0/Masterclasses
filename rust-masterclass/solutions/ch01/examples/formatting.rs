use std::fmt;
#[derive(Debug)]
struct ReceiptLine {
    quantity: u32,
    amount_minor: u64,
}
impl fmt::Display for ReceiptLine {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(
            f,
            "{} items: {} minor units",
            self.quantity, self.amount_minor
        )
    }
}
fn main() {
    let line = ReceiptLine {
        quantity: 3,
        amount_minor: 375,
    };
    println!("display={line}");
    println!("debug={line:?}");
    println!("fee={:.2}", 1.5);
}
