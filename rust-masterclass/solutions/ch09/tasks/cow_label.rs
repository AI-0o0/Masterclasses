use std::borrow::Cow;

fn ascii_normalized(input: &str) -> Cow<'_, str> {
    if input.bytes().all(|byte| !byte.is_ascii_uppercase()) {
        Cow::Borrowed(input)
    } else {
        Cow::Owned(input.to_ascii_lowercase())
    }
}

fn main() {
    let result = ascii_normalized("ACCOUNT");
    println!(
        "label={result} borrowed={}",
        matches!(&result, Cow::Borrowed(_))
    );
}
