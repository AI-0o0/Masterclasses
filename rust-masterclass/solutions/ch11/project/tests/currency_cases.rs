use currency_rounding::{MoneyError, parse_usd, round_to_increment};

#[test]
fn parses_table_of_valid_usd_values() {
    let cases = [("0", 0), ("12.3", 1_230), ("-0.05", -5), ("+7.99", 799)];
    for (input, expected) in cases {
        assert_eq!(parse_usd(input), Ok(expected), "input={input}");
    }
}

#[test]
fn rejects_invalid_precision_and_overflow() {
    assert_eq!(parse_usd("1.234"), Err(MoneyError::InvalidFormat));
    assert_eq!(parse_usd("92233720368547759"), Err(MoneyError::Overflow));
    assert_eq!(parse_usd("-92233720368547758.08"), Ok(i64::MIN));
}

#[test]
fn rounds_half_away_from_zero() {
    assert_eq!(round_to_increment(125, 50), Ok(150));
    assert_eq!(round_to_increment(-125, 50), Ok(-150));
    assert_eq!(round_to_increment(124, 50), Ok(100));
}

#[test]
fn rejects_non_positive_rounding_increment() {
    assert_eq!(round_to_increment(25, 0), Err(MoneyError::InvalidIncrement));
}
