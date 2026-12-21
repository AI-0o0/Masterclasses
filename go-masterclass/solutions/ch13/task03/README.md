# Task 3 reference — Deadline-bound HTTP client

Reuse one client and create each request with a context deadline. Close the body on every path, check the status code, and decode only successful responses. A delayed httptest handler can block until r.Context().Done so the test observes cancellation without sleep-based timing assumptions.
