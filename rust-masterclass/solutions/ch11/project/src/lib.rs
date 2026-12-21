//! Parse and round signed USD values using integer cents only.
//!
//!     use currency_rounding::{parse_usd, round_to_increment};
//!     assert_eq!(parse_usd("12.34"), Ok(1234));
//!     assert_eq!(round_to_increment(125, 50), Ok(150));

use std::error::Error;
use std::fmt;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum MoneyError {
    InvalidFormat,
    Overflow,
    InvalidIncrement,
}

impl fmt::Display for MoneyError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::InvalidFormat => {
                formatter.write_str("expected a signed amount with at most two decimal places")
            }
            Self::Overflow => formatter.write_str("amount is outside the supported range"),
            Self::InvalidIncrement => formatter.write_str("rounding increment must be positive"),
        }
    }
}

impl Error for MoneyError {}

pub fn parse_usd(input: &str) -> Result<i64, MoneyError> {
    let (negative, unsigned) = match input.strip_prefix('-') {
        Some(rest) => (true, rest),
        None => (false, input.strip_prefix('+').unwrap_or(input)),
    };
    if unsigned.is_empty() {
        return Err(MoneyError::InvalidFormat);
    }

    let (whole_text, fraction_text) = match unsigned.split_once('.') {
        Some((whole, fraction)) if !fraction.contains('.') => (whole, fraction),
        Some(_) => return Err(MoneyError::InvalidFormat),
        None => (unsigned, ""),
    };
    if whole_text.is_empty()
        || !whole_text.bytes().all(|byte| byte.is_ascii_digit())
        || fraction_text.len() > 2
        || !fraction_text.bytes().all(|byte| byte.is_ascii_digit())
    {
        return Err(MoneyError::InvalidFormat);
    }

    let whole = whole_text
        .parse::<u64>()
        .map_err(|_| MoneyError::Overflow)?;
    let fraction = match fraction_text.len() {
        0 => 0,
        1 => {
            fraction_text
                .parse::<u64>()
                .map_err(|_| MoneyError::InvalidFormat)?
                * 10
        }
        _ => fraction_text
            .parse::<u64>()
            .map_err(|_| MoneyError::InvalidFormat)?,
    };
    let cents = whole
        .checked_mul(100)
        .and_then(|value| value.checked_add(fraction))
        .ok_or(MoneyError::Overflow)?;
    if negative {
        if cents == (i64::MAX as u64) + 1 {
            Ok(i64::MIN)
        } else if cents <= i64::MAX as u64 {
            Ok(-(cents as i64))
        } else {
            Err(MoneyError::Overflow)
        }
    } else if cents <= i64::MAX as u64 {
        Ok(cents as i64)
    } else {
        Err(MoneyError::Overflow)
    }
}

pub fn round_to_increment(amount_minor: i64, increment_minor: i64) -> Result<i64, MoneyError> {
    if increment_minor <= 0 {
        return Err(MoneyError::InvalidIncrement);
    }
    let quotient = amount_minor / increment_minor;
    let remainder = amount_minor % increment_minor;
    let threshold = increment_minor / 2 + increment_minor % 2;
    let rounded_quotient = if remainder.unsigned_abs() >= threshold as u64 {
        quotient
            .checked_add(if amount_minor < 0 { -1 } else { 1 })
            .ok_or(MoneyError::Overflow)?
    } else {
        quotient
    };
    rounded_quotient
        .checked_mul(increment_minor)
        .ok_or(MoneyError::Overflow)
}
