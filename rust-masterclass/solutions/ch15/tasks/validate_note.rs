fn valid_note(title: &str, body: &str) -> bool {
    !title.trim().is_empty()
        && !title.chars().any(char::is_control)
        && title.chars().count() <= 80
        && body.chars().count() <= 2000
}

fn main() {
    let title = "Quarterly review";
    let body = "Confirm settlement and chargeback totals.";
    println!("valid={}", valid_note(title, body));
}

#[cfg(test)]
mod tests {
    use super::valid_note;

    #[test]
    fn rejects_empty_and_oversized_titles() {
        assert!(!valid_note("  ", "body"));
        assert!(!valid_note("Settlement\nplan", "body"));
        assert!(!valid_note(&"x".repeat(81), "body"));
    }

    #[test]
    fn accepts_limits_and_unicode_characters() {
        assert!(valid_note(&"界".repeat(80), &"a".repeat(2000)));
        assert!(!valid_note("title", &"a".repeat(2001)));
    }
}
