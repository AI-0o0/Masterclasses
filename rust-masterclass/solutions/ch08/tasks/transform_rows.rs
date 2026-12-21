fn settled_amounts(rows: &[(bool, u64)]) -> Vec<u64> {
    rows.iter()
        .filter(|(settled, _)| *settled)
        .map(|(_, amount)| *amount)
        .collect()
}

fn main() {
    let rows = [(true, 1_200), (false, 500), (true, 700)];
    let amounts = settled_amounts(&rows);
    let total: u64 = amounts.iter().copied().sum();
    println!("settled={amounts:?} total={total}");
}
