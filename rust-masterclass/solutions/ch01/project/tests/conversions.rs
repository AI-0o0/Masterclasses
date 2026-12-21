use unit_converter::{ConversionError, celsius_to_fahrenheit, kilometers_to_miles};
#[test]
fn known_conversions_work() {
    assert_eq!(celsius_to_fahrenheit(20.0), Ok(68.0));
    assert!((kilometers_to_miles(5.0).expect("finite input") - 3.106_855).abs() < 1e-9);
}
#[test]
fn non_finite_values_are_rejected() {
    assert_eq!(
        celsius_to_fahrenheit(f64::NAN),
        Err(ConversionError::NonFinite)
    );
}
