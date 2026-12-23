use async_payment_pipeline::{PipelineConfig, process_lines};
use std::{
    error::Error,
    time::{Duration, Instant},
};
use tokio::sync::watch;

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let path = std::env::args()
        .nth(1)
        .unwrap_or_else(|| "fixtures/payments.txt".into());
    let input = tokio::task::spawn_blocking(move || std::fs::read_to_string(path)).await??;
    let (sender, receiver) = watch::channel(false);
    let signal = tokio::spawn(async move {
        match tokio::signal::ctrl_c().await {
            Ok(()) => {
                let _ = sender.send(true);
            }
            Err(error) => {
                eprintln!("shutdown signal failed: {error}");
                // Dropping the sender also asks admission to stop.
            }
        }
    });
    let started = Instant::now();
    let result = process_lines(
        &input,
        PipelineConfig {
            capacity: 2,
            grace: Duration::from_secs(5),
        },
        receiver,
    )
    .await;
    signal.abort();
    let _ = signal.await;
    let report = result?;
    println!(
        "processed={} rejected={}",
        report.receipts.len(),
        report.rejected
    );
    eprintln!(
        "elapsed_ms={} stopped={}",
        started.elapsed().as_millis(),
        report.stopped
    );
    Ok(())
}
