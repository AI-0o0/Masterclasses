/// Converts whole dollars to cents, returning None if the result overflows.
///
/// ```
/// use ch01_examples::dollars_to_cents;
/// assert_eq!(dollars_to_cents(12), Some(1_200));
/// ```
pub fn dollars_to_cents(dollars: u64) -> Option<u64> {
    dollars.checked_mul(100)
}

#[cfg(test)]
mod tests {
    use super::dollars_to_cents;

    #[test]
    fn detects_overflow() {
        assert_eq!(dollars_to_cents(u64::MAX), None);
    }
}
