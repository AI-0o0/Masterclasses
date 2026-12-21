# Task 1 reference: validated environment

Use a lookup function so the parser is deterministic in tests. Trim values, apply defaults, and validate the level against a closed set before returning. Return a generic required-setting error for DATABASE_URL so credentials cannot leak through error text.

~~~go
switch level {
case "debug", "info", "warn", "error":
default:
    return Config{}, fmt.Errorf("LOG_LEVEL must be debug, info, warn, or error")
}
~~~

The function should return the default address :8080 and log level info when those two variables are omitted and DATABASE_URL is present.
