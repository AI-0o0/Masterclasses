use axum::{
    body::{Body, to_bytes},
    http::{Request, StatusCode},
};
use notes_api::{AppState, app};
use tower::ServiceExt;

#[tokio::test]
async fn health_returns_json_ok() {
    let response = app(AppState::new())
        .oneshot(
            Request::builder()
                .uri("/health")
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    assert_eq!(response.status(), StatusCode::OK);
    let body = to_bytes(response.into_body(), 1024).await.expect("body");
    assert_eq!(&body[..], br#"{"status":"ok"}"#);
}

#[tokio::test]
async fn creates_lists_and_reads_note() {
    let service = app(AppState::new());
    let request = Request::builder()
        .method("POST")
        .uri("/notes")
        .header("content-type", "application/json")
        .body(Body::from(include_str!("../fixtures/create-note.json")))
        .expect("request");
    let created = service.clone().oneshot(request).await.expect("response");
    assert_eq!(created.status(), StatusCode::CREATED);
    let body = to_bytes(created.into_body(), 1024).await.expect("body");
    let created: notes_api::Note = serde_json::from_slice(&body).expect("created note JSON");
    assert_eq!(created.id, 1);
    assert_eq!(created.title, "Settlement");
    let listed = service
        .clone()
        .oneshot(
            Request::builder()
                .uri("/notes")
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    assert_eq!(listed.status(), StatusCode::OK);
    let body = to_bytes(listed.into_body(), 1024).await.expect("body");
    let listed: Vec<notes_api::Note> = serde_json::from_slice(&body).expect("list JSON");
    assert_eq!(listed.as_slice(), std::slice::from_ref(&created));
    let fetched = service
        .oneshot(
            Request::builder()
                .uri(format!("/notes/{}", created.id))
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    assert_eq!(fetched.status(), StatusCode::OK);
    let body = to_bytes(fetched.into_body(), 1024).await.expect("body");
    let fetched: notes_api::Note = serde_json::from_slice(&body).expect("note JSON");
    assert_eq!(fetched, created);
}

#[tokio::test]
async fn rejects_bad_json_and_invalid_note() {
    let service = app(AppState::new());
    for (payload, expected_status) in [
        ("{", StatusCode::BAD_REQUEST),
        (
            r#"{"title":"  ","body":"x"}"#,
            StatusCode::UNPROCESSABLE_ENTITY,
        ),
    ] {
        let response = service
            .clone()
            .oneshot(
                Request::builder()
                    .method("POST")
                    .uri("/notes")
                    .header("content-type", "application/json")
                    .body(Body::from(payload))
                    .expect("request"),
            )
            .await
            .expect("response");
        assert_eq!(response.status(), expected_status);
    }
}

#[tokio::test]
async fn oversized_body_is_rejected_before_storage() {
    let service = app(AppState::new());
    let body = format!(
        "{{\"title\":\"note\",\"body\":\"{}\"}}",
        "x".repeat(16 * 1024)
    );
    let response = service
        .clone()
        .oneshot(
            Request::builder()
                .method("POST")
                .uri("/notes")
                .header("content-type", "application/json")
                .body(Body::from(body))
                .expect("request"),
        )
        .await
        .expect("response");
    assert_eq!(response.status(), StatusCode::PAYLOAD_TOO_LARGE);
    let listed = service
        .oneshot(
            Request::builder()
                .uri("/notes")
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    let body = to_bytes(listed.into_body(), 1024).await.expect("body");
    assert_eq!(&body[..], b"[]");
}

#[tokio::test]
async fn missing_note_is_404_and_openapi_is_available() {
    let service = app(AppState::new());
    let missing = service
        .clone()
        .oneshot(
            Request::builder()
                .uri("/notes/999")
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    assert_eq!(missing.status(), StatusCode::NOT_FOUND);
    let schema = service
        .oneshot(
            Request::builder()
                .uri("/openapi.json")
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    assert_eq!(schema.status(), StatusCode::OK);
    let body = to_bytes(schema.into_body(), 16 * 1024).await.expect("body");
    assert!(
        std::str::from_utf8(&body)
            .expect("utf8")
            .contains("/notes/{id}")
    );
}
