use std::{env, num::NonZeroU16};

#[derive(Debug, Eq, PartialEq)]
struct Config {
    port: NonZeroU16,
    database_url: String,
    log_filter: String,
}

impl Config {
    fn from_lookup(mut get: impl FnMut(&str) -> Option<String>) -> Result<Self, String> {
        let port_text = get("APP_PORT").unwrap_or_else(|| "8080".into());
        let port = port_text
            .parse::<NonZeroU16>()
            .map_err(|_| "APP_PORT must be an integer from 1 to 65535".to_owned())?;
        let database_url =
            get("DATABASE_URL").ok_or_else(|| "DATABASE_URL is required".to_owned())?;
        if !(database_url.starts_with("postgres://") || database_url.starts_with("postgresql://")) {
            return Err("DATABASE_URL must use the postgres scheme".into());
        }
        Ok(Self {
            port,
            database_url,
            log_filter: get("RUST_LOG").unwrap_or_else(|| "info".into()),
        })
    }
}

fn main() {
    let config = Config::from_lookup(|key| env::var(key).ok()).unwrap_or_else(|error| {
        eprintln!("configuration error: {error}");
        std::process::exit(2);
    });
    println!(
        "port={} log_filter={} database_url=redacted",
        config.port, config.log_filter
    );
}
