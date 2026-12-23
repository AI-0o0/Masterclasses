# Running API

A small FastAPI service with PostgreSQL. Python 3.12 and PostgreSQL 16 are pinned in the container workflow. The health endpoint checks the database connection.

## Local prerequisites

Docker Engine 27.5.1 or later and Docker Compose plugin 2.32.4 or later. Check with `docker --version` and `docker compose version`. Install current supported releases from the official Docker documentation.

## Run

```sh
docker compose up --build
```

Expected startup ends with the API listening on `0.0.0.0:8000`. In another terminal:

```sh
curl http://localhost:8000/health
curl -X POST http://localhost:8000/notes -H 'content-type: application/json' -d '{"text":"first note"}'
curl http://localhost:8000/notes
```

Expected responses include `{"status":"ok"}`, a created note with an integer `id`, and a list containing that note. Stop with Ctrl+C; remove containers with `docker compose down`. `docker compose down -v` also deletes local database data.
