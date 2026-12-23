use sqlx::postgres::PgPoolOptions;
use std::time::Duration;

fn main() {
    let mut options = PgPoolOptions::new();
    options.max_connections(8);
    options.acquire_timeout(Duration::from_secs(2));
    drop(options);
    println!("pool_max=8 acquire_timeout_seconds=2");
}
