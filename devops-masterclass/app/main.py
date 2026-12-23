from contextlib import asynccontextmanager
import os

import psycopg
from fastapi import FastAPI, HTTPException
from prometheus_client import Counter, Histogram, make_asgi_app
from pydantic import BaseModel, Field

DATABASE_URL = os.environ["DATABASE_URL"]

@asynccontextmanager
async def lifespan(app: FastAPI):
    with psycopg.connect(DATABASE_URL) as conn:
        conn.execute("CREATE TABLE IF NOT EXISTS notes (id BIGSERIAL PRIMARY KEY, text TEXT NOT NULL)")
    yield

app = FastAPI(title="Notes API", lifespan=lifespan)
app.mount("/metrics", make_asgi_app())
REQUESTS = Counter("http_requests_total", "HTTP requests", ["method", "path", "status"])
LATENCY = Histogram("http_request_duration_seconds", "HTTP request duration", ["method", "path"])

@app.middleware("http")
async def observe_requests(request, call_next):
    import time
    started = time.perf_counter()
    response = await call_next(request)
    path = request.url.path if request.url.path != "/metrics" else "/metrics"
    REQUESTS.labels(request.method, path, str(response.status_code)).inc()
    LATENCY.labels(request.method, path).observe(time.perf_counter() - started)
    return response

class NoteIn(BaseModel):
    text: str = Field(min_length=1, max_length=500)

@app.get("/health")
def health():
    try:
        with psycopg.connect(DATABASE_URL, connect_timeout=2) as conn:
            conn.execute("SELECT 1")
        return {"status": "ok"}
    except psycopg.Error as exc:
        raise HTTPException(status_code=503, detail="database unavailable") from exc

@app.get("/notes")
def list_notes():
    with psycopg.connect(DATABASE_URL) as conn:
        rows = conn.execute("SELECT id, text FROM notes ORDER BY id").fetchall()
    return [{"id": row[0], "text": row[1]} for row in rows]

@app.post("/notes", status_code=201)
def create_note(note: NoteIn):
    with psycopg.connect(DATABASE_URL) as conn:
        row = conn.execute("INSERT INTO notes (text) VALUES (%s) RETURNING id, text", (note.text,)).fetchone()
    return {"id": row[0], "text": row[1]}
