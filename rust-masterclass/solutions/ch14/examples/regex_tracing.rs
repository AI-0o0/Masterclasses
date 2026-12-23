use regex::Regex;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let email_shape = Regex::new(r"^[^@\s]+@[^@\s]+\.[^@\s]+$")?;
    let addresses = ["alice@example.com", "missing-at-sign"];
    let invalid = addresses
        .iter()
        .filter(|value| !email_shape.is_match(value))
        .count();
    tracing::info!(
        rows = addresses.len(),
        invalid,
        "email shape check complete"
    );
    println!("invalid_email_rows={invalid}");
    Ok(())
}
