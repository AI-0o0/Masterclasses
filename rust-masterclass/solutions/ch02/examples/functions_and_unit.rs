fn subtotal_after_fee(subtotal_minor: u64, fee_minor: u64) -> Option<u64> {
    subtotal_minor.checked_add(fee_minor)
}
fn record_quote(amount_minor: u64) {
    println!("quote recorded: {amount_minor} minor units");
}
fn main() {
    let total = subtotal_after_fee(2_500, 75);
    println!("total={total:?}");
    let recorded: () = record_quote(2_575);
    println!("unit={recorded:?}");
}
