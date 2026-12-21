fn main() {
    let amount = 1_200;
    let status = if amount <= 5_000 {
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
    let mut countdown = 2;
    while countdown > 0 {
        countdown -= 1;
    }
    let mut fees = 0;
    for fee in [10, 15, 25] {
        fees += fee;
    }
    let label = match fees {
        total if total >= 50 => "large",
        0 => "empty",
        _ => "small",
    };
    let Some(code) = Some(202) else {
        return;
    };
    println!("status={status} attempts={reviewed} remaining={countdown}");
    println!("fees={fees} label={label} code={code}");
}
