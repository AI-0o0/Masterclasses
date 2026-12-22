# Chapter 16 project starter — Authentication Service

Build a small HTTP authentication service with register, login, one-use refresh rotation, an authenticated profile endpoint, and auditor-only access. The complete requirements, file responsibilities, milestones, acceptance checklist, and stretch goals are in Chapter 16. Treat the project as a local protocol exercise: this starter has no durable storage, distributed rate limiting, or production key management.

Use the signatures in internal/auth/service.go and internal/auth/token.go. Implement the authentication logic without putting HTTP types in the auth package. Keep public login failures generic and never print passwords or tokens.

Run go test ./..., go test -race ./..., and go vet ./... from this directory as you implement the service. The complete reference implementation is in solutions/ch16/project.
