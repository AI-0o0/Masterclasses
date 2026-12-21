fn add_service_fee(amount: u64) -> u64 {
    amount + 25
}
fn apply_quote(amount: u64, adjustment: fn(u64) -> u64) -> u64 {
    adjustment(amount)
}
fn main() {
    let tax_bps = 500_u64;
    let estimate_tax = |amount: u64| amount * tax_bps / 10_000;
    let mut reviewed = 0;
    let mut record_review = |amount: u64| {
        reviewed += 1;
        amount + 10
    };
    let with_fee = apply_quote(2_000, add_service_fee);
    let with_tax = with_fee + estimate_tax(with_fee);
    let final_quote = record_review(with_tax);
    println!("final={final_quote} reviews={reviewed}");
}
