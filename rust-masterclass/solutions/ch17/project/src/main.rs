use std::{collections::BTreeMap, env};
use tracing::info;
use tracing_subscriber::EnvFilter;

fn main() {
    tracing_subscriber::fmt()
        .with_env_filter(
            EnvFilter::try_from_default_env().unwrap_or_else(|_| EnvFilter::new("info")),
        )
        .init();
    let values: BTreeMap<_, _> = env::vars().collect();
    match ch17_observable_api::parse_config(&values) {
        Ok(config) => {
            info!(address = %config.addr, pool_size = config.pool_size.get(), database_url = "redacted", "configuration validated")
        }
        Err(error) => {
            eprintln!("configuration error: {error}");
            std::process::exit(2);
        }
    }
}
