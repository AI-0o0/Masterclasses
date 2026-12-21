use std::env;
use std::process::ExitCode;

use rate_core::{BasisPoints, fee_minor};

fn main() -> ExitCode {
    match run(env::args().skip(1)) {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("error: {error}");
            ExitCode::FAILURE
        }
    }
}

fn run(mut arguments: impl Iterator<Item = String>) -> Result<(), String> {
    let amount = arguments
        .next()
        .ok_or_else(|| "usage: rate-cli <amount-minor> <basis-points>".to_owned())?
        .parse::<u64>()
        .map_err(|_| "amount must be an unsigned integer".to_owned())?;
    let raw_rate = arguments
        .next()
        .ok_or_else(|| "usage: rate-cli <amount-minor> <basis-points>".to_owned())?
        .parse::<u16>()
        .map_err(|_| "basis points must be an unsigned integer".to_owned())?;
    if arguments.next().is_some() {
        return Err("expected exactly two arguments".to_owned());
    }

    let rate = BasisPoints::try_from(raw_rate).map_err(|error| error.to_string())?;
    println!(
        "fee_minor={}",
        fee_minor(amount, rate).map_err(|error| error.to_string())?
    );
    Ok(())
}
