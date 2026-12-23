# Decisions

The repository uses bound SQL values and scopes reads and writes by tenant in each predicate. Notes have a monotonically increasing version for optimistic concurrency. The integration test suite can be extended against a disposable PostgreSQL database; the current test exercises pure validation without requiring a server.
