fn checked_receipt(quantity: u64, unit_minor: u64) -> Option<u64> {
    quantity.checked_mul(unit_minor)
}
fn main() {
    println!(
        "3 items: {} minor units",
        checked_receipt(3, 125).unwrap_or_default()
    );
}
#[cfg(test)]
mod tests {
    use super::checked_receipt;
    #[test]
    fn handles_total_and_overflow() {
        assert_eq!(checked_receipt(3, 125), Some(375));
        assert_eq!(checked_receipt(u64::MAX, 2), None);
    }
}
