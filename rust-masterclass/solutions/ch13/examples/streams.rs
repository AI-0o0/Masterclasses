use futures_util::{StreamExt, stream};

#[tokio::main]
async fn main() {
    let payments = stream::iter([10_u64, 20, 30]);
    let receipts = payments.then(|amount| async move { amount + 1 }).take(2);
    futures_util::pin_mut!(receipts);
    let mut total = 0;
    while let Some(receipt) = receipts.next().await {
        total += receipt;
    }
    println!("total={total}");
}
