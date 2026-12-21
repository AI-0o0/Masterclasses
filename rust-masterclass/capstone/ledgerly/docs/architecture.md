# Ledgerly architecture

The domain depends on no I/O. Service owns use cases and ports. Repository and platform implement infrastructure. API and worker are outer adapters. See the chapter specification for the complete diagram and dependency direction.

```mermaid
flowchart LR
    API[api binary] --> SERVICE[service ports]
    WORKER[worker binary] --> SERVICE
    SERVICE --> DOMAIN[domain crate]
    REPO[repository crate] --> SERVICE
    PLATFORM[platform crate] --> API
    PLATFORM --> WORKER
    REPO --> PG[(PostgreSQL)]
    WORKER --> NATS[(NATS JetStream)]
```
