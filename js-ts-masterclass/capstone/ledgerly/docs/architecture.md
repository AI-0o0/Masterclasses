# Ledgerly architecture

The API owns synchronous auth and command admission. PostgreSQL owns the atomic transfer transaction. The worker owns outbox publication, webhook delivery, and reconciliation. The domain is framework-free. See the capstone chapter for the diagrams, invariants, and failure model.
