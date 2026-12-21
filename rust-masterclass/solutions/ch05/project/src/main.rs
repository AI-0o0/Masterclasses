use std::process::ExitCode;
use transaction_categorizer::{Transaction, build_report};

fn main() -> ExitCode {
    let transactions = [
        Transaction::new(String::from("txn-1"), String::from("hardware"), 2_500),
        Transaction::new(String::from("txn-2"), String::from("shipping"), 400),
        Transaction::new(String::from("txn-3"), String::from("hardware"), -500),
    ];
    let report = match build_report(&transactions) {
        Ok(report) => report,
        Err(error) => {
            eprintln!("could not build report: {error:?}");
            return ExitCode::FAILURE;
        }
    };
    println!("categories={}", report.category_totals().len());
    for (category, amount) in report.category_totals() {
        println!("{category}={amount}");
    }
    println!("total={}", report.grand_total());
    ExitCode::SUCCESS
}
