use serde::Serialize;
use utoipa::{OpenApi, ToSchema};

#[derive(Serialize, ToSchema)]
struct Health {
    status: String,
}

#[utoipa::path(
    get,
    path = "/health",
    responses((status = 200, description = "Service is alive", body = Health))
)]
#[allow(dead_code)]
fn health_documentation() {}

#[derive(OpenApi)]
#[openapi(paths(health_documentation), components(schemas(Health)))]
struct ApiDoc;

fn main() {
    let document = ApiDoc::openapi();
    let json = document.to_json().expect("OpenAPI document serializes");
    println!("contains_health={}", json.contains("/health"));
}
