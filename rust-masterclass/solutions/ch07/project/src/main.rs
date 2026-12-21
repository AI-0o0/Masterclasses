use expense_tracker::{read_expenses_from_path, total_minor};
use std::process::ExitCode;

fn run() -> Result<(), Box<dyn std::error::Error>> {
    let expenses = read_expenses_from_path("fixtures/expenses.csv")?;
    let total = total_minor(&expenses)?;
    println!("expense_count={} total_minor={total}", expenses.len());
    Ok(())
}

fn main() -> ExitCode {
    match run() {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("expense report failed: {error}");
            ExitCode::FAILURE
        }
    }
}
