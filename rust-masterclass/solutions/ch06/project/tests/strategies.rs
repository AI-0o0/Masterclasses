use payment_strategies::{
    Card, PaymentStrategy, PositiveMinorUnits, QuoteError, Wallet, quote_dynamic, quote_static,
};
use std::convert::TryFrom;

#[test]
fn strategies_apply_distinct_fees_and_default_quote_behavior() {
    let amount = PositiveMinorUnits::new(5_000).expect("positive test amount");
    let card = quote_static(&Card, amount).expect("card quote");
    let wallet = quote_static(&Wallet, amount).expect("wallet quote");
    assert_eq!(card.fee_minor(), 100);
    assert_eq!(card.total_minor(), 5_100);
    assert_eq!(wallet.fee_minor(), 50);
    assert_eq!(wallet.total_minor(), 5_050);
}

#[test]
fn dynamic_dispatch_quotes_a_runtime_selected_set() {
    let amount = PositiveMinorUnits::new(2_000).expect("positive test amount");
    let strategies: Vec<Box<dyn PaymentStrategy>> = vec![Box::new(Card), Box::new(Wallet)];
    let quotes = quote_dynamic(&strategies, amount).expect("quotes should fit");
    assert_eq!(quotes.len(), 2);
    assert_eq!(quotes[0].method(), "card");
    assert_eq!(quotes[1].method(), "wallet");
}

#[test]
fn positive_amount_rejects_zero_negative_and_overflowing_quote() {
    assert!(PositiveMinorUnits::new(0).is_err());
    assert!(PositiveMinorUnits::try_from(-5).is_err());
    let largest = PositiveMinorUnits::new(u64::MAX).expect("nonzero u64 is valid");
    assert_eq!(quote_static(&Card, largest), Err(QuoteError::TotalOverflow));
}
