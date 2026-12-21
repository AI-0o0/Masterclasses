//! Small fee calculations shared by command-line and future service clients.

use std::error::Error;
use std::fmt;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct BasisPoints(u16);

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum RateError {
    OutOfRange(u16),
    Overflow,
}

impl fmt::Display for RateError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::OutOfRange(value) => write!(formatter, "basis points {value} exceed 10000"),
            Self::Overflow => formatter.write_str("fee calculation overflowed"),
        }
    }
}

impl Error for RateError {}

impl TryFrom<u16> for BasisPoints {
    type Error = RateError;

    fn try_from(value: u16) -> Result<Self, Self::Error> {
        if value > 10_000 {
            Err(RateError::OutOfRange(value))
        } else {
            Ok(Self(value))
        }
    }
}

impl BasisPoints {
    pub fn as_u16(self) -> u16 {
        self.0
    }
}

pub fn fee_minor(amount_minor: u64, rate: BasisPoints) -> Result<u64, RateError> {
    let fee = amount_minor
        .checked_mul(u64::from(rate.0))
        .ok_or(RateError::Overflow)?
        / 10_000;
    Ok(fee)
}

#[cfg(test)]
mod tests {
    use super::{BasisPoints, RateError, fee_minor};

    #[test]
    fn calculates_integer_minor_unit_fee() {
        let rate = BasisPoints::try_from(125).expect("valid rate");
        assert_eq!(fee_minor(20_000, rate), Ok(250));
    }

    #[test]
    fn rejects_rates_above_one_hundred_percent() {
        assert_eq!(
            BasisPoints::try_from(10_001),
            Err(RateError::OutOfRange(10_001))
        );
    }

    #[test]
    fn reports_multiplication_overflow() {
        let rate = BasisPoints::try_from(10_000).expect("valid rate");
        assert_eq!(fee_minor(u64::MAX, rate), Err(RateError::Overflow));
    }
}
