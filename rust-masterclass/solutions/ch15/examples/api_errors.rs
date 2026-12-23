use axum::{Json, http::StatusCode, response::IntoResponse};
use serde::Serialize;

#[derive(Debug)]
enum ApiError {
    NotFound,
    InvalidInput(&'static str),
}

#[derive(Serialize)]
struct ErrorBody {
    error: &'static str,
}

impl IntoResponse for ApiError {
    fn into_response(self) -> axum::response::Response {
        let (status, error) = match self {
            Self::NotFound => (StatusCode::NOT_FOUND, "note not found"),
            Self::InvalidInput(message) => (StatusCode::UNPROCESSABLE_ENTITY, message),
        };
        (status, Json(ErrorBody { error })).into_response()
    }
}

fn main() {
    let _not_found = ApiError::NotFound;
    let (status, error) = match ApiError::InvalidInput("title is required") {
        ApiError::NotFound => (StatusCode::NOT_FOUND, "note not found"),
        ApiError::InvalidInput(message) => (StatusCode::UNPROCESSABLE_ENTITY, message),
    };
    println!("status={} error={error}", status.as_u16());
}
