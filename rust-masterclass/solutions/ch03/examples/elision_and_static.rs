fn first_word(text: &str) -> &str {
    text.split_whitespace().next().unwrap_or("")
}
fn main() {
    let receipt = String::from("invoice settled");
    println!("first={}", first_word(&receipt));
    let label: &'static str = "approved";
    println!("label={label}");
}
