#[tokio::main]
async fn main() -> Result<(), tokio::task::JoinError> {
    let settlement_rows = vec![10_u64, 20, 30];
    let checksum =
        tokio::task::spawn_blocking(move || settlement_rows.into_iter().sum::<u64>()).await?;
    println!("checksum={checksum}");
    Ok(())
}
