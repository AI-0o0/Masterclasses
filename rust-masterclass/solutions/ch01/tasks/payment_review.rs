fn main() {
    let amount = 1_200;
    let limit = 5_000;
    let status = if amount == 0 {
        "empty"
    } else if amount <= limit {
        "within_limit"
    } else {
        "over_limit"
    };
    let mut attempts = 0;
    let reviewed = loop {
        attempts += 1;
        if attempts == 3 {
            break attempts;
        }
    };
    let mut fee_total = 0;
    for fee in [10, 15, 25] {
        fee_total += fee;
    }
    let _review = match fee_total {
        value if value >= 50 => "large",
        _ => "small",
    };
    println!("status={status} attempts={reviewed} fee_total={fee_total}");
}
