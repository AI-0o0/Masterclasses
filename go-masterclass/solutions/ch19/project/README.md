# Shippable service reference

Use Go 1.23. Run make fmt check build. Build with make build VERSION=1.0.0 COMMIT=abc123 BUILD_DATE=2026-12-22.

Run docker compose up --build -d --wait, then curl -fsS localhost:8080/health and curl -fsS localhost:8080/version. Stop with docker compose down. The binary includes -check-health for distroless container health checks. Runtime uses a non-root user, no shell, and CA roots from distroless.

CI builds, vets, race-tests, lints and scans. GitHub execution must be verified on the remote repository. Kubernetes resources are teaching defaults; replace the example image with a pinned release digest and measure limits before deployment. Roll back by restoring the previous immutable image digest and verifying health and version. Never roll a schema backward without a compatibility plan.
