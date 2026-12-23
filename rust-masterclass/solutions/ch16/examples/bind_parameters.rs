use sqlx::{Postgres, query};

fn main() {
    let _query = query::<Postgres>(
        "SELECT id FROM notes WHERE tenant_id = $1 AND id = $2",
    )
    .bind(41_i64)
    .bind(900_i64);
    println!("query=bound tenant_filter=true");
}
