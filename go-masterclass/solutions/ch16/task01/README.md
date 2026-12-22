# Task 1 reference — Versioned password records

The project reference in ../project/internal/auth/service.go demonstrates salted Argon2id records and constant-time derived-key comparison. A production parser should validate all fields and cap accepted memory, iteration, and parallelism settings before invoking Argon2.
