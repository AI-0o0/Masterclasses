use tracing::{info, info_span};
use tracing_subscriber::EnvFilter;

fn main() {
    tracing_subscriber::fmt()
        .with_env_filter(EnvFilter::new("info"))
        .with_target(false)
        .without_time()
        .init();
    let span = info_span!(
        "http.request",
        request_id = "req-7f3a",
        method = "GET",
        route = "/v1/notes/{id}"
    );
    let _entered = span.enter();
    info!(status = 200_u16, elapsed_ms = 4_u64, "request completed");
}
