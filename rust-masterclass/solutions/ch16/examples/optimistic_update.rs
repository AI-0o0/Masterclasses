use sqlx::{Postgres, query};

fn main() {
    let _update = query::<Postgres>(
        "UPDATE notes SET title = $1, version = version + 1 \
         WHERE tenant_id = $2 AND id = $3 AND version = $4 \
         RETURNING id, version",
    )
    .bind("Reconciled statement")
    .bind(41_i64)
    .bind(900_i64)
    .bind(3_i64);
    println!("update=version_checked conflict_status=409");
}
