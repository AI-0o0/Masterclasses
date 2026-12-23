#[tokio::main]
async fn main() -> Result<(), tokio::task::JoinError> {
    let (sender, mut receiver) = tokio::sync::mpsc::channel(2);
    let producer = tokio::spawn(async move {
        for sequence in 1..=3 {
            if sender.send(sequence).await.is_err() {
                return;
            }
        }
    });

    while let Some(sequence) = receiver.recv().await {
        println!("item={sequence}");
    }
    producer.await?;
    Ok(())
}
