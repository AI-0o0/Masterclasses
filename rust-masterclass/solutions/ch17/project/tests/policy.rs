use ch17_observable_api::{normalize_route, parse_config, readiness};
use std::collections::BTreeMap;

#[test]
fn validates_config_and_never_echoes_database_secret() {
    let mut values = BTreeMap::from([(
        "DATABASE_URL".into(),
        "postgres://user:secret@localhost/db".into(),
    )]);
    let config = parse_config(&values).unwrap();
    assert_eq!(config.pool_size.get(), 8);
    values.insert("POOL_SIZE".into(), "0".into());
    let error = parse_config(&values).unwrap_err();
    assert!(!error.contains("secret"));
}

#[test]
fn readiness_and_route_labels_are_bounded() {
    assert_eq!(readiness(true, true, true), 200);
    assert_eq!(readiness(false, true, true), 503);
    assert_eq!(normalize_route("/v1/notes/123"), "/v1/notes/{id}");
}
