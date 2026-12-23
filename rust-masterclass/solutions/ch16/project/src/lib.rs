//! Tenant-aware note validation and PostgreSQL repository.
use sqlx::{PgPool, Row};

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct Note {
    pub id: i64,
    pub tenant_id: i64,
    pub title: String,
    pub body: String,
    pub version: i64,
}

#[derive(Debug, Eq, PartialEq)]
pub enum NoteError {
    InvalidTitle,
    NotFoundOrConflict,
    Database(String),
}

pub fn validate_title(title: &str) -> Result<(), NoteError> {
    if title.trim().is_empty() || title.chars().count() > 200 {
        Err(NoteError::InvalidTitle)
    } else {
        Ok(())
    }
}

pub async fn create(
    pool: &PgPool,
    tenant_id: i64,
    title: &str,
    body: &str,
) -> Result<Note, NoteError> {
    validate_title(title)?;
    let row = sqlx::query("INSERT INTO notes (tenant_id,title,body) VALUES ($1,$2,$3) RETURNING id,tenant_id,title,body,version")
        .bind(tenant_id).bind(title).bind(body).fetch_one(pool).await.map_err(db_error)?;
    Ok(Note {
        id: row.get("id"),
        tenant_id: row.get("tenant_id"),
        title: row.get("title"),
        body: row.get("body"),
        version: row.get("version"),
    })
}

pub async fn get(pool: &PgPool, tenant_id: i64, id: i64) -> Result<Option<Note>, NoteError> {
    let row = sqlx::query(
        "SELECT id,tenant_id,title,body,version FROM notes WHERE tenant_id=$1 AND id=$2",
    )
    .bind(tenant_id)
    .bind(id)
    .fetch_optional(pool)
    .await
    .map_err(db_error)?;
    Ok(row.map(|r| Note {
        id: r.get("id"),
        tenant_id: r.get("tenant_id"),
        title: r.get("title"),
        body: r.get("body"),
        version: r.get("version"),
    }))
}

pub async fn update_title(
    pool: &PgPool,
    tenant_id: i64,
    id: i64,
    expected_version: i64,
    title: &str,
) -> Result<Note, NoteError> {
    validate_title(title)?;
    let row = sqlx::query("UPDATE notes SET title=$1, version=version+1 WHERE tenant_id=$2 AND id=$3 AND version=$4 RETURNING id,tenant_id,title,body,version")
        .bind(title).bind(tenant_id).bind(id).bind(expected_version).fetch_optional(pool).await.map_err(db_error)?;
    row.map(|r| Note {
        id: r.get("id"),
        tenant_id: r.get("tenant_id"),
        title: r.get("title"),
        body: r.get("body"),
        version: r.get("version"),
    })
    .ok_or(NoteError::NotFoundOrConflict)
}

fn db_error(error: sqlx::Error) -> NoteError {
    NoteError::Database(error.to_string())
}
