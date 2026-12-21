use std::convert::TryFrom;

#[derive(Debug, PartialEq, Eq)]
struct PositiveMinorUnits(u64);

#[derive(Debug, PartialEq, Eq)]
struct InvalidAmount;

impl TryFrom<i64> for PositiveMinorUnits {
    type Error = InvalidAmount;

    fn try_from(value: i64) -> Result<Self, Self::Error> {
        u64::try_from(value)
            .ok()
            .filter(|amount| *amount > 0)
            .map(Self)
            .ok_or(InvalidAmount)
    }
}

fn main() {
    println!("valid={:?}", PositiveMinorUnits::try_from(725_i64));
    println!("invalid={:?}", PositiveMinorUnits::try_from(-1_i64));
}
