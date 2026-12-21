# Task 2 reference: request IDs

Generate 16 random bytes with crypto/rand, hex-encode them, set X-Request-ID, and store the value under a package-private context key. If secure randomness fails, return an internal error and log the cause without writing a malformed ID. Wrap ResponseWriter to record the first status code and default an unwritten response to 200. After the handler returns, log method, route pattern, status, elapsed duration, and request ID. Avoid raw URL paths and bodies.
