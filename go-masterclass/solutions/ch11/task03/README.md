# Task 3 reference — Deterministic HTTP client test

Start an httptest.Server with a handler for success, non-2xx, and delayed responses. Point the client at the server URL and close the server with defer. Use request contexts and assert status/error behavior without contacting any public endpoint.
