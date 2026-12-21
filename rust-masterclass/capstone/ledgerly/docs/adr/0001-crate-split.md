# ADR 0001 — crate split

Keep domain free of I/O and async runtime dependencies. Service owns use cases and ports. Repository owns SQLx. Platform owns configuration, pools, telemetry, and shared error mapping. API owns HTTP and worker owns scheduled delivery and reconciliation. This split makes domain and service tests run with in-memory fakes and keeps infrastructure policy at the edges.
