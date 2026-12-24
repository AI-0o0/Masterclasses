# Tool and server boundary

The simulator uses synthetic in-memory records only. A production proposal must identify the server owner and version, authenticate its identity and transport, review schemas and data retention, authorize every requested record in application code, and validate every result. Start with read-only scope. Any write needs exact human approval, current-state revalidation, an idempotency key, and an auditable result. Stop on identity/schema drift, scope mismatch, timeout with ambiguous effect, or exhausted budget.
