use word_frequency::{count_words, total_words};

#[test]
fn counts_repeated_and_distinct_tokens() {
    let input = String::from("red blue red");
    let counts = count_words(&input);
    assert_eq!(counts.get("red"), Some(&2));
    assert_eq!(counts.get("blue"), Some(&1));
    assert_eq!(total_words(&counts), 3);
}

#[test]
fn empty_input_has_no_tokens() {
    let input = String::new();
    let counts = count_words(&input);
    assert!(counts.is_empty());
    assert_eq!(total_words(&counts), 0);
}
