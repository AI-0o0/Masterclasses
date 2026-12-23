# Observability decisions

Use stable route templates and bounded pool sizes. Configuration errors identify the invalid key without printing its value. Liveness remains process-local; readiness can include dependency checks with explicit timeouts. Request-specific detail belongs in structured logs and traces, never unbounded metric labels.
