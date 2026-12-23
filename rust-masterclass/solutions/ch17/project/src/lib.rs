use std::{collections::BTreeMap, net::SocketAddr, num::NonZeroU16};

#[derive(Debug, Eq, PartialEq)]
pub struct Config {
    pub addr: SocketAddr,
    pub pool_size: NonZeroU16,
    pub database_url: String,
}

pub fn parse_config(values: &BTreeMap<String, String>) -> Result<Config, String> {
    let addr = values
        .get("APP_ADDR")
        .map(String::as_str)
        .unwrap_or("127.0.0.1:3000")
        .parse()
        .map_err(|_| "APP_ADDR must be a socket address")?;
    let pool_size = values
        .get("POOL_SIZE")
        .map(String::as_str)
        .unwrap_or("8")
        .parse::<NonZeroU16>()
        .map_err(|_| "POOL_SIZE must be positive")?;
    if pool_size.get() > 64 {
        return Err("POOL_SIZE must not exceed 64".into());
    }
    let database_url = values
        .get("DATABASE_URL")
        .cloned()
        .ok_or("DATABASE_URL is required")?;
    if !database_url.starts_with("postgres://") && !database_url.starts_with("postgresql://") {
        return Err("DATABASE_URL must use postgres scheme".into());
    }
    Ok(Config {
        addr,
        pool_size,
        database_url,
    })
}

pub fn readiness(database_ok: bool, broker_required: bool, broker_ok: bool) -> u16 {
    if database_ok && (!broker_required || broker_ok) {
        200
    } else {
        503
    }
}

pub fn normalize_route(path: &str) -> &'static str {
    if path == "/health" {
        "/health"
    } else if path == "/ready" {
        "/ready"
    } else {
        "/v1/notes/{id}"
    }
}
