fn apply_twice<F>(operation: F, value: u64) -> u64
where
    F: Fn(u64) -> u64,
{
    operation(operation(value))
}

fn main() {
    let rate_percent = 5_u64;
    let add_fee = |amount| amount + amount * rate_percent / 100;
    println!("two fees applied={}", apply_twice(add_fee, 1_000));

    let total = {
        let mut total = 0_u64;
        {
            let mut record = |amount| total += amount;
            record(300);
            record(450);
        }
        total
    };
    println!("recorded={total}");

    let batch_name = String::from("settlement-42");
    let consume_name = move || batch_name;
    println!("consumed={}", consume_name());
}
