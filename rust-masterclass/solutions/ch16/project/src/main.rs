use sqlx::postgres::PgPoolOptions;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let url = std::env::var("DATABASE_URL")?;
    let pool = PgPoolOptions::new()
        .max_connections(8)
        .connect(&url)
        .await?;
    sqlx::migrate!("./migrations").run(&pool).await?;
    println!("persistent-notes database=migrated pool_max=8");
    pool.close().await;
    Ok(())
}
