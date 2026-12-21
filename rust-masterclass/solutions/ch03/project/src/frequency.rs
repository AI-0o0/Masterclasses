use std::collections::HashMap;

// Keep the named lifetime visible here so learners can match the signature to
// the ownership relationship explained in Chapter 03.
#[allow(clippy::needless_lifetimes)]
pub fn count_words<'text>(text: &'text str) -> HashMap<&'text str, usize> {
    let mut counts = HashMap::new();
    for token in text.split_whitespace() {
        *counts.entry(token).or_insert(0) += 1;
    }
    counts
}

pub fn total_words(counts: &HashMap<&str, usize>) -> usize {
    counts.values().sum()
}
