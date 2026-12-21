#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct QuoteInput {
    pub subtotal_minor: u64,
    pub discount_bps: u64,
    pub tax_bps: u64,
    pub fee_minor: u64,
}
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Quote {
    pub subtotal_minor: u64,
    pub discount_minor: u64,
    pub tax_minor: u64,
    pub fee_minor: u64,
    pub total_minor: u64,
}
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum PricingError {
    RateOutOfRange,
    ArithmeticOverflow,
}
fn rate_amount(amount: u64, bps: u64) -> Result<u64, PricingError> {
    amount
        .checked_mul(bps)
        .map(|value| value / 10_000)
        .ok_or(PricingError::ArithmeticOverflow)
}
pub fn calculate(input: QuoteInput) -> Result<Quote, PricingError> {
    if input.discount_bps > 10_000 || input.tax_bps > 10_000 {
        return Err(PricingError::RateOutOfRange);
    }
    let discount_minor = rate_amount(input.subtotal_minor, input.discount_bps)?;
    let discounted = input
        .subtotal_minor
        .checked_sub(discount_minor)
        .ok_or(PricingError::ArithmeticOverflow)?;
    let tax_minor = rate_amount(discounted, input.tax_bps)?;
    let total_minor = discounted
        .checked_add(tax_minor)
        .and_then(|value| value.checked_add(input.fee_minor))
        .ok_or(PricingError::ArithmeticOverflow)?;
    Ok(Quote {
        subtotal_minor: input.subtotal_minor,
        discount_minor,
        tax_minor,
        fee_minor: input.fee_minor,
        total_minor,
    })
}
