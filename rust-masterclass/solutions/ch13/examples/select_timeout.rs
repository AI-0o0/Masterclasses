use std::time::Duration;
use tokio::time::{sleep, timeout};

#[tokio::main]
async fn main() {
    tokio::select! {
        () = sleep(Duration::from_millis(1)) => println!("shutdown=selected"),
        () = sleep(Duration::from_secs(1)) => println!("work=finished"),
    }

    let timed = timeout(Duration::from_millis(1), sleep(Duration::from_secs(1))).await;
    println!("timed_out={}", timed.is_err());
}
