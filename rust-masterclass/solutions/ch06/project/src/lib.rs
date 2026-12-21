use std::convert::TryFrom;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct PositiveMinorUnits(u64);

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct InvalidAmount;

impl PositiveMinorUnits {
    pub fn new(amount_minor: u64) -> Result<Self, InvalidAmount> {
        if amount_minor == 0 {
            Err(InvalidAmount)
        } else {
            Ok(Self(amount_minor))
        }
    }

    pub fn get(self) -> u64 {
        self.0
    }
}

impl TryFrom<i64> for PositiveMinorUnits {
    type Error = InvalidAmount;

    fn try_from(amount_minor: i64) -> Result<Self, Self::Error> {
        u64::try_from(amount_minor)
            .ok()
            .and_then(|amount| Self::new(amount).ok())
            .ok_or(InvalidAmount)
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum QuoteError {
    InvalidAmount,
    TotalOverflow,
}

impl From<InvalidAmount> for QuoteError {
    fn from(_: InvalidAmount) -> Self {
        Self::InvalidAmount
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PaymentQuote {
    method: &'static str,
    amount_minor: u64,
    fee_minor: u64,
    total_minor: u64,
}

impl PaymentQuote {
    pub fn method(&self) -> &'static str {
        self.method
    }

    pub fn amount_minor(&self) -> u64 {
        self.amount_minor
    }

    pub fn fee_minor(&self) -> u64 {
        self.fee_minor
    }

    pub fn total_minor(&self) -> u64 {
        self.total_minor
    }
}

pub trait PaymentStrategy {
    fn name(&self) -> &'static str;

    fn fee_minor(&self, amount: PositiveMinorUnits) -> u64;

    fn quote(&self, amount: PositiveMinorUnits) -> Result<PaymentQuote, QuoteError> {
        let fee_minor = self.fee_minor(amount);
        let total_minor = amount
            .get()
            .checked_add(fee_minor)
            .ok_or(QuoteError::TotalOverflow)?;
        Ok(PaymentQuote {
            method: self.name(),
            amount_minor: amount.get(),
            fee_minor,
            total_minor,
        })
    }
}

#[derive(Debug, Default, Clone, Copy)]
pub struct Card;

impl PaymentStrategy for Card {
    fn name(&self) -> &'static str {
        "card"
    }

    fn fee_minor(&self, amount: PositiveMinorUnits) -> u64 {
        amount.get() / 50
    }
}

#[derive(Debug, Default, Clone, Copy)]
pub struct Wallet;

impl PaymentStrategy for Wallet {
    fn name(&self) -> &'static str {
        "wallet"
    }

    fn fee_minor(&self, amount: PositiveMinorUnits) -> u64 {
        amount.get() / 100
    }
}

pub fn quote_static(
    strategy: &impl PaymentStrategy,
    amount: PositiveMinorUnits,
) -> Result<PaymentQuote, QuoteError> {
    strategy.quote(amount)
}

pub fn quote_dynamic(
    strategies: &[Box<dyn PaymentStrategy>],
    amount: PositiveMinorUnits,
) -> Result<Vec<PaymentQuote>, QuoteError> {
    strategies
        .iter()
        .map(|strategy| strategy.quote(amount))
        .collect()
}
