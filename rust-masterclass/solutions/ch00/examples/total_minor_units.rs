fn total_minor_units(prices: &[u64]) -> Option<u64> {
    prices
        .iter()
        .try_fold(0_u64, |total, price| total.checked_add(*price))
}

fn main() {
    let receipt = [1_250, 375, 2_000];
    match total_minor_units(&receipt) {
        Some(total) => println!("total_minor_units={total}"),
        None => println!("total overflowed"),
    }
}
