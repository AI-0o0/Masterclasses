fn fee_minor(amount_minor: u64, basis_points: u16) -> Option<u64> {
    amount_minor
        .checked_mul(u64::from(basis_points))
        .map(|product| product / 10_000)
}

fn main() {
    let cases = [
        (20_000, 125, Some(250)),
        (9_999, 0, Some(0)),
        (u64::MAX, 10_000, None),
    ];
    for (amount, rate, expected) in cases {
        assert_eq!(fee_minor(amount, rate), expected);
    }
    println!("table_cases_passed={}", cases.len());
}
