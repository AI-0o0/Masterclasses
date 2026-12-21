fn main() {
    let balances = [100_u32, 120, 90, 110, 130];
    let changes: Vec<_> = balances
        .windows(2)
        .map(|pair| pair[1] as i32 - pair[0] as i32)
        .collect();
    let page_totals: Vec<_> = balances
        .chunks(2)
        .map(|page| page.iter().sum::<u32>())
        .collect();
    println!("changes={changes:?} page_totals={page_totals:?}");
}
