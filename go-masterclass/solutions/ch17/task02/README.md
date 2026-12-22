# Task 2 reference — Layer boundary

The reference service in ../project/internal/service/notes.go accepts a repository port and owns title validation and idempotency. The HTTP adapter maps domain failures to status codes without reaching into storage.
