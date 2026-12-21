use payment_strategies::{Card, PaymentStrategy, PositiveMinorUnits, Wallet, quote_dynamic};
use std::process::ExitCode;

fn main() -> ExitCode {
    let amount = match PositiveMinorUnits::new(5_000) {
        Ok(amount) => amount,
        Err(_) => {
            eprintln!("amount must be positive");
            return ExitCode::FAILURE;
        }
    };
    let strategies: Vec<Box<dyn PaymentStrategy>> = vec![Box::new(Card), Box::new(Wallet)];
    match quote_dynamic(&strategies, amount) {
        Ok(quotes) => {
            for quote in quotes {
                println!(
                    "{} amount={} fee={} total={}",
                    quote.method(),
                    quote.amount_minor(),
                    quote.fee_minor(),
                    quote.total_minor()
                );
            }
            ExitCode::SUCCESS
        }
        Err(error) => {
            eprintln!("cannot quote payment: {error:?}");
            ExitCode::FAILURE
        }
    }
}
