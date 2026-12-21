use pricing_cli::{PricingError, QuoteInput, calculate};
fn sample() -> QuoteInput {
    QuoteInput {
        subtotal_minor: 10_000,
        discount_bps: 500,
        tax_bps: 800,
        fee_minor: 25,
    }
}
#[test]
fn calculates_in_documented_order() {
    let quote = calculate(sample()).expect("sample quote is valid");
    assert_eq!(
        (quote.discount_minor, quote.tax_minor, quote.total_minor),
        (500, 760, 10_285)
    );
}
#[test]
fn rejects_rate_over_one_hundred_percent() {
    let input = QuoteInput {
        discount_bps: 10_001,
        ..sample()
    };
    assert_eq!(calculate(input), Err(PricingError::RateOutOfRange));
}
#[test]
fn reports_intermediate_overflow() {
    let input = QuoteInput {
        subtotal_minor: u64::MAX,
        discount_bps: 1,
        ..sample()
    };
    assert_eq!(calculate(input), Err(PricingError::ArithmeticOverflow));
}
