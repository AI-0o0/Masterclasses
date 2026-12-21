use std::collections::{BTreeMap, HashMap, HashSet};

fn main() {
    let mut counts = HashMap::new();
    for sku in ["SKU-17", "SKU-20", "SKU-17"] {
        *counts.entry(sku).or_insert(0_u32) += 1;
    }
    let mut rows: Vec<_> = counts.iter().collect();
    rows.sort_unstable_by_key(|(sku, _)| *sku);
    for (sku, count) in rows {
        println!("{sku}={count}");
    }

    let mut totals = BTreeMap::new();
    totals.insert("hardware", 2_500_u64);
    totals.insert("shipping", 400);
    let categories: HashSet<_> = ["hardware", "shipping"].into_iter().collect();
    println!(
        "ordered={totals:?} has_hardware={}",
        categories.contains("hardware")
    );
}
