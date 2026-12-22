# Refactored Notes — reference project

The service wires the memory adapter into the application service and HTTP transport. POST requires an Idempotency-Key. Repeating the same key and request returns the original note; reusing a key with a different payload returns 409. The memory adapter appends one outbox event under the same lock as note and key storage.

Run go test ./..., go test -race ./..., and go vet ./... from this directory. The in-memory outbox is a teaching adapter, not durable delivery. A production adapter must persist the note, idempotency result, and outbox row atomically.
