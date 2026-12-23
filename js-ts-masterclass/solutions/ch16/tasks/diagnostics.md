# Task: diagnose a TypeScript error without casting

Given a TypeScript diagnostic, record the expected type, the inferred type, and the exact expression where they diverge. Then repair the data flow or narrow untrusted input at runtime. Do not use `any`, a broad assertion, or a non-null assertion as the fix.

Suggested diagnostic: `response.json()` is assigned directly to a domain interface, but the current TypeScript library types it as `any` or `unknown` depending on the declarations in use. Explain why neither declaration proves the remote payload is valid, then parse it at the boundary and test both a valid and malformed response.

Acceptance criteria:

- State what the static checker knows and what it cannot know about the remote server.
- Validate every field required by the domain value.
- Preserve large minor-unit amounts as decimal strings.
- Add tests for malformed values and run typecheck, lint, formatting, and tests.
- Do not use `as unknown as`, `any`, or `!` to silence the diagnostic.
