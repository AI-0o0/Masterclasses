# Task 3 reference: bounded metric labels

Use exactly three labels: method, route template, and status code. The method and status sets are bounded by the HTTP API and the route template comes from registered router patterns. A caller-controlled user ID, request ID, or full URL is unbounded and can multiply time-series count with every request. Put request IDs in logs and trace attributes instead.
