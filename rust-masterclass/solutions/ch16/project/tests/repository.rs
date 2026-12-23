use ch16_persistent_notes::{NoteError, create, get, update_title, validate_title};
use sqlx::postgres::PgPoolOptions;

async fn test_pool() -> Option<sqlx::PgPool> {
    let url = std::env::var("DATABASE_URL").ok()?;
    let pool = PgPoolOptions::new()
        .max_connections(2)
        .connect(&url)
        .await
        .ok()?;
    sqlx::migrate!("./migrations").run(&pool).await.ok()?;
    Some(pool)
}

#[test]
fn title_validation_rejects_blank_and_long_titles() {
    assert_eq!(validate_title("  "), Err(NoteError::InvalidTitle));
    assert_eq!(
        validate_title(&"x".repeat(201)),
        Err(NoteError::InvalidTitle)
    );
    assert_eq!(validate_title("Quarterly statement"), Ok(()));
}

#[tokio::test]
async fn repository_is_tenant_scoped_and_rejects_stale_updates() {
    let Some(pool) = test_pool().await else {
        eprintln!("DATABASE_URL unavailable; PostgreSQL test not run");
        return;
    };

    let tenant = 700_000_000_i64 + rand_suffix();
    let note = create(&pool, tenant, "First title", "Private body")
        .await
        .expect("create note");
    assert_eq!(
        get(&pool, tenant, note.id).await.expect("tenant read"),
        Some(note.clone())
    );
    assert_eq!(
        get(&pool, tenant + 1, note.id)
            .await
            .expect("other tenant read"),
        None
    );

    let updated = update_title(&pool, tenant, note.id, note.version, "Updated title")
        .await
        .expect("first update");
    assert_eq!(updated.version, note.version + 1);
    assert_eq!(
        update_title(&pool, tenant, note.id, note.version, "Stale write").await,
        Err(NoteError::NotFoundOrConflict)
    );

    sqlx::query("DELETE FROM notes WHERE tenant_id = $1")
        .bind(tenant)
        .execute(&pool)
        .await
        .expect("cleanup test notes");
}

fn rand_suffix() -> i64 {
    std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .expect("clock after epoch")
        .as_nanos() as i64
        % 1_000_000_000
}
