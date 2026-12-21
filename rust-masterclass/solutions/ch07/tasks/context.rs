use std::error::Error;
use std::fmt;
use std::num::ParseIntError;

#[derive(Debug)]
struct RowAmountError {
    line: usize,
    source: ParseIntError,
}

impl fmt::Display for RowAmountError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(formatter, "line {} has an invalid amount", self.line)
    }
}

impl Error for RowAmountError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        Some(&self.source)
    }
}

fn parse_row_amount(line_number: usize, input: &str) -> Result<i64, RowAmountError> {
    input.trim().parse().map_err(|source| RowAmountError {
        line: line_number,
        source,
    })
}

fn main() {
    match parse_row_amount(3, "many") {
        Ok(amount) => println!("amount={amount}"),
        Err(error) => println!(
            "context={error}; cause={}",
            error.source().expect("parse cause")
        ),
    }
}
