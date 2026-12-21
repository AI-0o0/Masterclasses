fn parse_minor_units(input: &str) -> Result<i64, &'static str> {
    let amount = input.trim().parse::<i64>().map_err(|_| "not an integer")?;
    if amount < 0 {
        return Err("amount cannot be negative");
    }
    Ok(amount)
}

fn main() {
    println!("valid={:?}", parse_minor_units("825"));
    println!("malformed={:?}", parse_minor_units("eight"));
    println!("negative={:?}", parse_minor_units("-5"));
}
