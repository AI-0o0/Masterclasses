fn checked_sum(values: &[u64]) -> Option<u64> {
    values
        .iter()
        .try_fold(0_u64, |sum, value| sum.checked_add(*value))
}
fn first_word(text: &str) -> &str {
    text.split_whitespace().next().unwrap_or("")
}
fn main() {
    let values = vec![120_u64, 80, 50];
    println!(
        "total={:?}, first={}",
        checked_sum(&values),
        first_word("monthly invoice paid")
    );
}
