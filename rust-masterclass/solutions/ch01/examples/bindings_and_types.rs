const MAX_MINOR: u64 = 250_000;
static EDITION: &str = "2024";
fn main() {
    let currency = "USD";
    let mut amount: u64 = 1_250;
    amount += 250;
    let amount = amount * 2;
    let (code, total) = (currency, amount);
    let limits = [100_u64, 250, MAX_MINOR];
    let active = true;
    let marker = '£';
    println!(
        "edition={EDITION} currency={code} total={total} max={:?}",
        limits[2]
    );
    println!("count={} active={active} marker={marker}", 3_u32);
}
