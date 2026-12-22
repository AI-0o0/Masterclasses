# Task 3 reference — Strict request boundary

See ../project/internal/httpapi/server.go. Its decoder limits bytes, rejects unknown properties, and requires EOF after one JSON value. Validation errors are intentionally generic at the login boundary.
