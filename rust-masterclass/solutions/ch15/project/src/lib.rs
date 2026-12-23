use axum::{
    Json, Router,
    extract::{Path, State, rejection::JsonRejection},
    http::StatusCode,
    response::{IntoResponse, Response},
    routing::get,
};
use serde::{Deserialize, Serialize};
use std::{
    collections::BTreeMap,
    sync::{Arc, Mutex},
    time::Duration,
};
use tower_http::{limit::RequestBodyLimitLayer, timeout::TimeoutLayer, trace::TraceLayer};
use utoipa::{OpenApi, ToSchema};

#[derive(Clone)]
pub struct AppState {
    store: Arc<Mutex<Store>>,
}

#[derive(Default)]
struct Store {
    next_id: u64,
    notes: BTreeMap<u64, Note>,
}

#[derive(Clone, Debug, Deserialize, Serialize, PartialEq, ToSchema)]
pub struct Note {
    pub id: u64,
    pub title: String,
    pub body: String,
}

#[derive(Debug, Deserialize, ToSchema)]
#[serde(deny_unknown_fields)]
pub struct CreateNote {
    pub title: String,
    pub body: String,
}

#[derive(Debug, Serialize, ToSchema)]
struct ErrorBody {
    error: &'static str,
}

#[derive(Debug)]
pub enum ApiError {
    InvalidInput(&'static str),
    InvalidJson,
    PayloadTooLarge,
    NotFound,
    Internal,
}

impl IntoResponse for ApiError {
    fn into_response(self) -> Response {
        let (status, message) = match self {
            Self::InvalidInput(message) => (StatusCode::UNPROCESSABLE_ENTITY, message),
            Self::InvalidJson => (
                StatusCode::BAD_REQUEST,
                "request body must be valid note JSON",
            ),
            Self::PayloadTooLarge => (StatusCode::PAYLOAD_TOO_LARGE, "request body too large"),
            Self::NotFound => (StatusCode::NOT_FOUND, "note not found"),
            Self::Internal => (StatusCode::INTERNAL_SERVER_ERROR, "internal server error"),
        };
        (status, Json(ErrorBody { error: message })).into_response()
    }
}

impl AppState {
    pub fn new() -> Self {
        Self {
            store: Arc::new(Mutex::new(Store::default())),
        }
    }
}

impl Default for AppState {
    fn default() -> Self {
        Self::new()
    }
}

#[derive(Serialize, ToSchema)]
struct Health {
    status: &'static str,
}

#[utoipa::path(get, path = "/health", responses((status = 200, body = Health)))]
async fn health() -> Json<Health> {
    Json(Health { status: "ok" })
}

#[utoipa::path(get, path = "/notes", responses((status = 200, body = [Note])))]
async fn list_notes(State(state): State<AppState>) -> Result<Json<Vec<Note>>, ApiError> {
    let store = state.store.lock().map_err(|_| ApiError::Internal)?;
    Ok(Json(store.notes.values().cloned().collect()))
}

#[utoipa::path(get, path = "/notes/{id}", params(("id" = u64, Path)), responses((status = 200, body = Note), (status = 404)))]
async fn get_note(
    Path(id): Path<u64>,
    State(state): State<AppState>,
) -> Result<Json<Note>, ApiError> {
    let store = state.store.lock().map_err(|_| ApiError::Internal)?;
    store
        .notes
        .get(&id)
        .cloned()
        .map(Json)
        .ok_or(ApiError::NotFound)
}

#[utoipa::path(post, path = "/notes", request_body = CreateNote, responses((status = 201, body = Note), (status = 400), (status = 413), (status = 422)))]
async fn create_note(
    State(state): State<AppState>,
    payload: Result<Json<CreateNote>, JsonRejection>,
) -> Result<(StatusCode, Json<Note>), ApiError> {
    let Json(input) = payload.map_err(|error| {
        if error.status() == StatusCode::PAYLOAD_TOO_LARGE {
            ApiError::PayloadTooLarge
        } else {
            ApiError::InvalidJson
        }
    })?;
    let title = input.title.trim();
    if title.is_empty() || title.chars().count() > 80 {
        return Err(ApiError::InvalidInput(
            "title must contain 1 to 80 characters",
        ));
    }
    if input.body.chars().count() > 2000 {
        return Err(ApiError::InvalidInput(
            "body must contain at most 2000 characters",
        ));
    }
    let mut store = state.store.lock().map_err(|_| ApiError::Internal)?;
    store.next_id = store.next_id.checked_add(1).ok_or(ApiError::Internal)?;
    let note = Note {
        id: store.next_id,
        title: title.to_owned(),
        body: input.body,
    };
    store.notes.insert(note.id, note.clone());
    Ok((StatusCode::CREATED, Json(note)))
}

#[derive(OpenApi)]
#[openapi(
    paths(health, list_notes, get_note, create_note),
    components(schemas(Note, CreateNote, Health))
)]
struct ApiDoc;

async fn openapi() -> Json<utoipa::openapi::OpenApi> {
    Json(ApiDoc::openapi())
}

pub fn app(state: AppState) -> Router {
    Router::new()
        .route("/health", get(health))
        .route("/notes", get(list_notes).post(create_note))
        .route("/notes/{id}", get(get_note))
        .route("/openapi.json", get(openapi))
        .layer(TimeoutLayer::with_status_code(
            StatusCode::REQUEST_TIMEOUT,
            Duration::from_secs(3),
        ))
        .layer(RequestBodyLimitLayer::new(16 * 1024))
        .layer(TraceLayer::new_for_http())
        .with_state(state)
}
