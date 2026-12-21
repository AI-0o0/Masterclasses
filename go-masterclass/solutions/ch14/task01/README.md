# Task 1 reference: budget the PostgreSQL pool

Assume the connection budget is shared by four API replicas plus migrations and administration. Cap each API pool at 20 connections: `4 × 20 = 80`, leaving 40 connections for controlled jobs, migrations, monitoring, and operational reserve. The real value should be checked against measured demand and the server's total connection limit.

```go
poolConfig.MaxConns = 20
poolConfig.MinConns = 2
poolConfig.MaxConnLifetime = 30 * time.Minute
poolConfig.MaxConnIdleTime = 5 * time.Minute
pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
defer cancel()
if err := pool.Ping(pingCtx); err != nil {
    return fmt.Errorf("ping PostgreSQL: %w", err)
}
```

The pool limit applies per process, so increasing replicas raises the total possible connections. Startup Ping verifies reachability; the timeout prevents a hung startup. Keep pool bounds configurable because server capacity and workload change.
