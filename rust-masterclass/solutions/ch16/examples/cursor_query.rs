use sqlx::{Postgres, QueryBuilder};

fn main() {
    let mut query = QueryBuilder::<Postgres>::new(
        "SELECT id, title FROM notes WHERE tenant_id = ",
    );
    query
        .push_bind(41_i64)
        .push(" AND (created_at, id) > (")
        .push_bind("2026-01-01T00:00:00Z")
        .push(", ")
        .push_bind(900_i64)
        .push(") ORDER BY created_at, id LIMIT ")
        .push_bind(50_i64);
    let _query = query.build();
    println!("cursor_order=created_at,id limit=50");
}
