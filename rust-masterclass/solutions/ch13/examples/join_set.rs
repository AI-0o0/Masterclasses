use tokio::task::JoinSet;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let mut jobs = JoinSet::new();
    for payment_id in [41_u64, 42, 43] {
        jobs.spawn(async move { payment_id * 10 });
    }

    let mut results = Vec::new();
    while let Some(joined) = jobs.join_next().await {
        results.push(joined?);
    }
    results.sort_unstable();
    println!("settlements={results:?}");
    Ok(())
}
