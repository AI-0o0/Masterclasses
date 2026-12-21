//! Small pure functions make table-style unit tests easy to read.
//!
//!     use ch11_examples::checked_total;
//!     assert_eq!(checked_total(&[120, 80]), Some(200));
//!     assert_eq!(checked_total(&[u64::MAX, 1]), None);

pub fn checked_total(amounts: &[u64]) -> Option<u64> {
    amounts
        .iter()
        .try_fold(0_u64, |total, amount| total.checked_add(*amount))
}

#[cfg(test)]
mod tests {
    use super::checked_total;

    #[test]
    fn totals_a_table_of_receipts() {
        let cases = [
            (&[120, 80][..], Some(200)),
            (&[][..], Some(0)),
            (&[u64::MAX, 1][..], None),
        ];
        for (amounts, expected) in cases {
            assert_eq!(checked_total(amounts), expected, "amounts={amounts:?}");
        }
    }

    #[test]
    #[should_panic(expected = "deliberate invariant demonstration")]
    fn should_panic_is_for_a_specific_panic_contract() {
        panic!("deliberate invariant demonstration");
    }
}
