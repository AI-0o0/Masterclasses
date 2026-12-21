fn add_processing_fee(subtotal_minor: u64, fee_minor: u64) -> Option<u64> {
    subtotal_minor.checked_add(fee_minor)
}
fn record_quote(total_minor: u64) {
    println!("quote recorded: {total_minor} minor units");
}
fn main() {
    let total = add_processing_fee(2_500, 75);
    println!("{total:?}");
    if let Some(value) = total {
        record_quote(value);
    }
}
