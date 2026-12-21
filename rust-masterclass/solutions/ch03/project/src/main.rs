use std::process::ExitCode;
use word_frequency::{count_words, total_words};

fn main() -> ExitCode {
    let args: Vec<_> = std::env::args().skip(1).collect();
    let separator = char::from(32).to_string();
    let joined = args.join(&separator);
    let input = if joined.is_empty() {
        "rust rust ownership"
    } else {
        joined.as_str()
    };
    let counts = count_words(input);
    let mut entries: Vec<_> = counts.iter().collect();
    entries.sort_by(|left, right| left.0.cmp(right.0));
    println!("total={}", total_words(&counts));
    for (token, count) in entries {
        println!("{token}={count}");
    }
    ExitCode::SUCCESS
}
