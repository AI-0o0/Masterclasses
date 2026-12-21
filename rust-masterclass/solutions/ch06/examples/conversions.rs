use std::ops::Add;

#[derive(Debug, Default, Clone, Copy, PartialEq, Eq)]
struct MinorUnits(i64);

impl Add for MinorUnits {
    type Output = Self;

    fn add(self, rhs: Self) -> Self::Output {
        Self(self.0 + rhs.0)
    }
}

impl From<u16> for MinorUnits {
    fn from(value: u16) -> Self {
        Self(i64::from(value))
    }
}

#[derive(Debug, PartialEq, Eq)]
struct PositiveAmount(u64);

#[derive(Debug, PartialEq, Eq)]
struct NonPositiveAmount;

impl TryFrom<i64> for PositiveAmount {
    type Error = NonPositiveAmount;

    fn try_from(value: i64) -> Result<Self, Self::Error> {
        u64::try_from(value)
            .ok()
            .filter(|amount| *amount > 0)
            .map(Self)
            .ok_or(NonPositiveAmount)
    }
}

fn first_item<T: IntoIterator>(items: T) -> Option<T::Item> {
    items.into_iter().next()
}

fn main() {
    let total = MinorUnits::from(400_u16) + MinorUnits::from(75_u16);
    println!("total={total:?}");
    println!("default={:?}", MinorUnits::default());
    println!("validated={:?}", PositiveAmount::try_from(900_i64));
    println!("first={:?}", first_item(["charge-1", "charge-2"]));
}
