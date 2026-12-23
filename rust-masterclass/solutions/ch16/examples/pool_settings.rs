use sqlx::postgres::PgPoolOptions;
use std::time::Duration;

fn main() {
    let options = PgPoolOptions::new()
        .max_connections(8)
        .acquire_timeout(Duration::from_secs(2));
    drop(options);
    println!("pool_max=8 acquire_timeout_seconds=2");
}
