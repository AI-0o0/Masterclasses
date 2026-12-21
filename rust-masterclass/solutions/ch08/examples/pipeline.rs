use std::collections::{BTreeMap, BTreeSet};

fn main() {
    let charges = [1_200_u64, 400, 700];
    let fees = [50_u64, 10, 25];
    let billable: Vec<_> = charges
        .into_iter()
        .zip(fees)
        .filter(|(charge, _)| *charge >= 500)
        .map(|(charge, fee)| charge + fee)
        .collect();
    let (total, item_count) = billable
        .iter()
        .copied()
        .fold((0_u64, 0_usize), |(sum, count), amount| {
            (sum + amount, count + 1)
        });
    let categories: BTreeSet<_> = ["fees", "payments", "fees"].into_iter().collect();
    let counts: BTreeMap<_, _> = [("ERROR", 1_u32), ("INFO", 2)].into_iter().collect();
    let parsed: Result<Vec<_>, _> = ["12", "30"].into_iter().map(str::parse::<u16>).collect();

    println!("billable={billable:?} total={total} count={item_count}");
    println!("categories={categories:?} counts={counts:?} parsed={parsed:?}");
}
