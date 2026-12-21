use std::collections::{BTreeMap, HashMap};

fn main() {
    let mut counts = HashMap::new();
    for category in ["food", "travel", "food"] {
        *counts.entry(category).or_insert(0_u32) += 1;
    }
    let ordered: BTreeMap<_, _> = counts.into_iter().collect();
    println!("{ordered:?}");
}
