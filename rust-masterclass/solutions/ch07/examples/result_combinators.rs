fn positive_amount(input: &str) -> Result<u64, String> {
    input
        .trim()
        .parse::<u64>()
        .map_err(|_| format!("not an unsigned amount: {input}"))
        .and_then(|amount| {
            if amount == 0 {
                Err("amount must be greater than zero".to_owned())
            } else {
                Ok(amount)
            }
        })
}

fn memo_or_default(memo: Option<&str>) -> Result<&str, &'static str> {
    memo.filter(|value| !value.trim().is_empty())
        .ok_or("a memo is required")
}

fn main() {
    println!("amount={:?}", positive_amount("1250"));
    println!("invalid={:?}", positive_amount("twelve"));
    println!("memo={:?}", memo_or_default(Some("  invoice-204  ")));
}
