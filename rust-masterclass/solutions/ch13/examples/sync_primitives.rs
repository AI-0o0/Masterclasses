use std::sync::Arc;
use tokio::sync::{Mutex, RwLock, Semaphore, oneshot};

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let limit = Arc::new(Semaphore::new(1));
    let total = Arc::new(Mutex::new(0_u64));
    let description = Arc::new(RwLock::new(String::from("settlements")));
    let (sender, receiver) = oneshot::channel();
    let child_total = Arc::clone(&total);
    let child_limit = Arc::clone(&limit);
    let task = tokio::spawn(async move {
        let _permit = child_limit.acquire_owned().await?;
        {
            let mut count = child_total.lock().await;
            *count += 1;
        }
        // No guard is retained while sending the completion message.
        let _ = sender.send(());
        Ok::<(), tokio::sync::AcquireError>(())
    });
    receiver.await?;
    task.await??;
    let snapshot = *total.lock().await;
    let label = description.read().await.clone();
    println!("{label}={snapshot}");
    Ok(())
}
