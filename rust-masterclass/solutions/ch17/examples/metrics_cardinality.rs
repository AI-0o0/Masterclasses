use std::collections::BTreeSet;

fn main() {
    let routes = [
        "/v1/notes/{id}",
        "/v1/notes/{id}",
        "/health",
        "/v1/notes/{id}",
    ];
    let route_labels: BTreeSet<_> = routes.into_iter().collect();
    println!(
        "requests_total=4 route_label_values={} user_id_label=forbidden",
        route_labels.len()
    );
}
