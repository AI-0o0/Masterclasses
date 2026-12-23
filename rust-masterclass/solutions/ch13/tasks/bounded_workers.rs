use tokio::task::JoinSet;

#[tokio::main]
async fn main() -> Result<(), tokio::task::JoinError> {
    const LIMIT: usize = 8;
    let mut tasks = JoinSet::new();
    let mut outputs = Vec::new();
    let mut peak = 0;
    for payment_id in 0..10_000_u64 {
        if tasks.len() == LIMIT {
            outputs.push(tasks.join_next().await.expect("nonempty set")?);
        }
        tasks.spawn(async move { (payment_id, payment_id * 10) });
        peak = peak.max(tasks.len());
    }
    while let Some(result) = tasks.join_next().await {
        outputs.push(result?);
    }
    outputs.sort_unstable_by_key(|row| row.0);
    assert_eq!(outputs.len(), 10_000);
    assert!(peak <= LIMIT);
    println!("processed={} peak={peak}", outputs.len());
    Ok(())
}
