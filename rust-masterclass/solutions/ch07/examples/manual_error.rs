use std::error::Error;
use std::fmt;
use std::num::ParseIntError;

#[derive(Debug)]
enum PaymentParseError {
    MissingSeparator,
    EmptyDescription,
    InvalidAmount(ParseIntError),
}

impl fmt::Display for PaymentParseError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::MissingSeparator => write!(formatter, "expected description,amount"),
            Self::EmptyDescription => write!(formatter, "description cannot be empty"),
            Self::InvalidAmount(_) => write!(formatter, "amount is not a valid integer"),
        }
    }
}

impl Error for PaymentParseError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            Self::InvalidAmount(source) => Some(source),
            Self::MissingSeparator | Self::EmptyDescription => None,
        }
    }
}

impl From<ParseIntError> for PaymentParseError {
    fn from(source: ParseIntError) -> Self {
        Self::InvalidAmount(source)
    }
}

#[derive(Debug, PartialEq, Eq)]
struct Payment {
    description: String,
    amount_minor: i64,
}

fn parse_payment(line: &str) -> Result<Payment, PaymentParseError> {
    let Some((description, amount)) = line.split_once(',') else {
        return Err(PaymentParseError::MissingSeparator);
    };
    let description = description.trim();
    if description.is_empty() {
        return Err(PaymentParseError::EmptyDescription);
    }
    let amount_minor = amount.trim().parse::<i64>()?;
    Ok(Payment {
        description: description.to_owned(),
        amount_minor,
    })
}

fn main() {
    match parse_payment("invoice-204,1250") {
        Ok(payment) => println!("parsed={payment:?}"),
        Err(error) => println!("error={error}"),
    }
}
