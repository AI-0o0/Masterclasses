#[derive(Debug, PartialEq)]
pub enum ConversionError {
    NonFinite,
}

pub fn celsius_to_fahrenheit(value: f64) -> Result<f64, ConversionError> {
    if value.is_finite() {
        Ok(value * 9.0 / 5.0 + 32.0)
    } else {
        Err(ConversionError::NonFinite)
    }
}

pub fn kilometers_to_miles(value: f64) -> Result<f64, ConversionError> {
    if value.is_finite() {
        Ok(value * 0.621_371)
    } else {
        Err(ConversionError::NonFinite)
    }
}
