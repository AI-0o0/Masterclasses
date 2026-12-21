fn first_word(text: &str) -> &str {
    text.split_whitespace().next().unwrap_or("")
}
fn total_minor_units(amounts: &[u64]) -> Option<u64> {
    amounts
        .iter()
        .try_fold(0_u64, |total, amount| total.checked_add(*amount))
}
fn append_marker(text: &mut String) {
    text.push('!');
}
fn main() {
    let mut memo = String::from("invoice paid");
    let word = first_word(&memo);
    println!("first={word}");
    append_marker(&mut memo);
    println!("memo={memo}");
    let amounts = vec![100_u64, 250, 300];
    println!("sum={:?}", total_minor_units(&amounts));
}
