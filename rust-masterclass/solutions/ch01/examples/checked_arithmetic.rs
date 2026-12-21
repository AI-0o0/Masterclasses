fn checked_total(values: &[u8]) -> Option<u8> {
    values
        .iter()
        .try_fold(0_u8, |sum, value| sum.checked_add(*value))
}
fn main() {
    println!("checked={:?}", checked_total(&[10, 20]));
    println!("overflow={:?}", checked_total(&[200, 100]));
}
