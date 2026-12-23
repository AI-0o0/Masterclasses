use async_payment_pipeline::{PipelineConfig, PipelineError, process_lines};
use std::time::Duration;
use tokio::sync::watch;

fn config() -> PipelineConfig {
    PipelineConfig {
        capacity: 1,
        grace: Duration::from_secs(5),
    }
}

#[tokio::test]
async fn processes_in_source_order_with_backpressure() {
    let (_sender, receiver) = watch::channel(false);
    let report = process_lines(include_str!("../fixtures/payments.txt"), config(), receiver)
        .await
        .expect("valid synthetic payments");
    assert_eq!(
        report
            .receipts
            .iter()
            .map(|row| (row.payment_id, row.amount_minor))
            .collect::<Vec<_>>(),
        vec![(41, 101), (42, 201), (43, 301)]
    );
    assert!(!report.stopped);
}

#[tokio::test]
async fn rejects_bad_input_before_starting() {
    let (_sender, receiver) = watch::channel(false);
    assert!(matches!(
        process_lines("41,100\nbroken", config(), receiver).await,
        Err(PipelineError::Malformed { line: 2 })
    ));
}

#[tokio::test]
async fn rejects_zero_capacity() {
    let (_sender, receiver) = watch::channel(false);
    let mut config = config();
    config.capacity = 0;
    assert!(matches!(
        process_lines("41,100", config, receiver).await,
        Err(PipelineError::ZeroCapacity)
    ));
}

#[tokio::test]
async fn rejects_zero_grace() {
    let (_sender, receiver) = watch::channel(false);
    let mut config = config();
    config.grace = Duration::ZERO;
    assert!(matches!(
        process_lines("41,100", config, receiver).await,
        Err(PipelineError::ZeroGrace)
    ));
}

#[tokio::test]
async fn preexisting_shutdown_accepts_nothing() {
    let (_sender, receiver) = watch::channel(true);
    let report = process_lines("41,100", config(), receiver)
        .await
        .expect("orderly shutdown");
    assert!(report.stopped);
    assert!(report.receipts.is_empty());
}

#[tokio::test]
async fn worker_error_survives_channel_closure() {
    let (_sender, receiver) = watch::channel(false);
    let input = format!("41,{}\n42,1\n43,1", i64::MAX);
    assert!(matches!(
        process_lines(&input, config(), receiver).await,
        Err(PipelineError::Overflow { line: 1 })
    ));
}

#[tokio::test(start_paused = true)]
async fn live_shutdown_drains_accepted_work() {
    let (sender, receiver) = watch::channel(false);
    // The producer fills its capacity-one queue, then yields for the worker.
    // Current-thread scheduling plus a large input leaves work for shutdown.
    let input = (1..=10_000)
        .map(|id| format!("{id},100"))
        .collect::<Vec<_>>()
        .join("\n");
    let task = tokio::spawn(async move { process_lines(&input, config(), receiver).await });
    tokio::task::yield_now().await;
    sender.send(true).expect("live pipeline");
    let report = task.await.expect("task joined").expect("drained");
    assert!(report.stopped);
    assert!(report.receipts.len() < 10_000);
    assert!(
        report
            .receipts
            .iter()
            .enumerate()
            .all(|(index, row)| row.sequence == index)
    );
}

#[tokio::test]
async fn benign_watch_update_does_not_drop_first_row() {
    let (sender, receiver) = watch::channel(false);
    sender.send(false).expect("receiver exists");
    let report = process_lines("41,100\n42,200", config(), receiver)
        .await
        .expect("benign update");
    assert_eq!(report.receipts.len(), 2);
    assert_eq!(report.receipts[0].payment_id, 41);
    assert!(!report.stopped);
}
