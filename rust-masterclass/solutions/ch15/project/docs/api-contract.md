# Notes API contract

The service binds to 127.0.0.1:3000. JSON responses use UTF-8 and errors have the shape {"error":"stable public message"}. The API is a learning example and has no authentication or persistence.

| Method | Path | Success | Failure cases |
|---|---|---|---|
| GET | /health | 200 with {"status":"ok"} | none |
| GET | /notes | 200 with notes ordered by ascending numeric ID | 500 on poisoned in-memory state |
| POST | /notes | 201 with the created note | 400 malformed/unknown JSON, 413 body over 16 KiB, 422 invalid title/body, 408 timeout |
| GET | /notes/{id} | 200 with the note | 400 malformed path ID, 404 unknown ID |
| GET | /openapi.json | 200 with generated OpenAPI JSON | serialization failure |

Titles are trimmed and must contain 1–80 Unicode scalar values. Bodies must contain at most 2,000 Unicode scalar values. Note bodies are not logged. The body limit is 16 KiB and the handler timeout is three seconds.
