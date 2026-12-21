use pricing_cli::{QuoteInput, calculate};
use std::process::ExitCode;
fn run(args: &[String]) -> Result<String, String> {
    if args == ["--help"] {
        return Ok(
            "usage: pricing <subtotal_minor> <discount_bps> <tax_bps> <fee_minor>".to_owned(),
        );
    }
    if args.len() != 4 {
        return Err("expected four numeric values".to_owned());
    }
    let mut values = args.iter().map(|arg| {
        arg.parse::<u64>()
            .map_err(|_| format!("invalid unsigned integer: {arg}"))
    });
    let input = QuoteInput {
        subtotal_minor: values
            .next()
            .ok_or_else(|| "missing subtotal".to_owned())??,
        discount_bps: values
            .next()
            .ok_or_else(|| "missing discount rate".to_owned())??,
        tax_bps: values
            .next()
            .ok_or_else(|| "missing tax rate".to_owned())??,
        fee_minor: values.next().ok_or_else(|| "missing fee".to_owned())??,
    };
    let quote = calculate(input).map_err(|error| format!("pricing failed: {error:?}"))?;
    Ok(format!(
        "subtotal={} discount={} tax={} fee={} total={}",
        quote.subtotal_minor,
        quote.discount_minor,
        quote.tax_minor,
        quote.fee_minor,
        quote.total_minor
    ))
}
fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().skip(1).collect();
    match run(&args) {
        Ok(output) => {
            println!("{output}");
            ExitCode::SUCCESS
        }
        Err(error) => {
            eprintln!("pricing: {error}");
            ExitCode::from(2)
        }
    }
}
