use axum::{Json, Router, body::Body, extract::State, http::Request, routing::get};
use serde::{Deserialize, Serialize};
use std::sync::{Arc, Mutex};
use tower::ServiceExt;

#[derive(Clone)]
struct AppState(Arc<Mutex<usize>>);

#[derive(Deserialize, Serialize)]
struct Health {
    status: String,
}

async fn health() -> Json<Health> {
    Json(Health {
        status: "ok".to_owned(),
    })
}

async fn note_count(State(state): State<AppState>) -> Json<usize> {
    let count = *state.0.lock().expect("brief in-memory lock");
    Json(count)
}

#[tokio::main]
async fn main() {
    let state = AppState(Arc::new(Mutex::new(0)));
    let app = Router::new()
        .route("/health", get(health))
        .route("/notes/count", get(note_count))
        .with_state(state);
    let health_response = app
        .clone()
        .oneshot(
            Request::builder()
                .uri("/health")
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    let health_body = axum::body::to_bytes(health_response.into_body(), 128)
        .await
        .expect("health body");
    let count_response = app
        .oneshot(
            Request::builder()
                .uri("/notes/count")
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    let count_body = axum::body::to_bytes(count_response.into_body(), 128)
        .await
        .expect("count body");
    let health: Health = serde_json::from_slice(&health_body).expect("health JSON");
    let count: usize = serde_json::from_slice(&count_body).expect("count JSON");
    println!("health={} note_count={count}", health.status);
}
