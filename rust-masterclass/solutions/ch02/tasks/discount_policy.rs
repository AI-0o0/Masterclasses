fn add_service_fee(amount: u64) -> u64 {
    amount + 25
}
fn apply(amount: u64, adjustment: fn(u64) -> u64) -> u64 {
    adjustment(amount)
}
fn main() {
    let discount_bps = 100_u64;
    let discount = |amount: u64| amount * discount_bps / 10_000;
    let subtotal = 2_000_u64;
    let discounted = subtotal - discount(subtotal);
    let final_amount = apply(discounted, add_service_fee);
    println!("discounted={discounted} final={final_amount}");
}
