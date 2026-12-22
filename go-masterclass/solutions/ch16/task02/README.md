# Task 2 reference — Strict token validation

See ../project/internal/auth/token.go. The parser pins HS256 and requires issuer, audience, and expiry. The service deliberately maps parser details to the same public invalid-credentials result.
