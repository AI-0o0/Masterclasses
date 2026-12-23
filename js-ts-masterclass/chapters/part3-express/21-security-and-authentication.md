# 21 · Security and Authentication

## Overview

Security is a sequence of trust boundaries. A backend receives untrusted bytes, validates their shape, authenticates a principal, authorizes each action against server-side policy, and limits damage when inputs or dependencies misbehave. This chapter covers password hashing, signed tokens, browser sessions, authorization, rate limits, JavaScript-specific attack surfaces, and dependency hygiene.

## Learning objectives

- Hash passwords with Argon2id and explain why encryption or a fast hash is not a replacement.
- Validate JWT signatures and claims while explicitly pinning accepted algorithms.
- Design refresh-token rotation and replay detection without storing bearer secrets.
- Distinguish authentication, authorization, CSRF, CORS, and XSS defenses.
- Recognize prototype pollution, ReDoS, unsafe evaluation/deserialization, path traversal, and SSRF.
- Apply rate limits, request-size limits, safe secret handling, and dependency review.

## Password storage and authentication

Passwords are low-entropy human secrets. Store a salted, deliberately expensive password hash and verify a submitted password against that hash. Argon2id combines memory-hard work with resistance to side-channel patterns. Its parameters should be benchmarked on production-class hardware and tuned to current guidance; do not copy a magic setting from an old blog post.

The project uses the maintained argon2 package and its Argon2id mode. The returned encoded string includes the salt and parameters needed to verify it, so do not add a separate plaintext password field.

> **Common misconception** A password hash can be decrypted. A secure password hash is one-way; verification repeats the password-hashing operation and compares the result.

> **Idiomatic way** Return the same generic login failure for unknown users and wrong passwords, and apply rate limits before expensive password verification.

### Mid-chapter task: password policy

Add a policy for maximum length and reject embedded NUL/control characters before hashing. State why length limits should prevent denial of service without silently truncating passwords. Difficulty: Medium. Reference: the [authentication project](../../solutions/ch21/project/README.md).

## JWTs, sessions, and refresh rotation

A JWT is a serialized claim set plus a signature or MAC. Its payload is encoded, not encrypted. Verification must check the signature, allowed algorithm, issuer, audience, subject, and expiry. Never trust decoded claims from an unverified token, never allow alg=none, and never select an algorithm merely because an attacker supplied that header.

Use short-lived access tokens and a refresh-token mechanism that can be revoked. A rotating refresh token is a bearer secret: store only a cryptographic digest, replace it on use, and keep a token-family identifier. If a revoked token appears again, revoke the family and require reauthentication. The database transaction must make old-token revocation and new-token insertion atomic.

### Predict the output 1

~~~js
const jwtPayload = { role: "admin" };
console.log(jwtPayload.role);
~~~

<details><summary>Answer</summary>

admin. Reading a decoded object proves only that bytes were parsed, not that a trusted issuer signed them.

</details>

### Predict the output 2

~~~js
const acceptedAlgorithms = new Set(["HS256"]);
console.log(acceptedAlgorithms.has("none"), acceptedAlgorithms.has("HS256"));
~~~

<details><summary>Answer</summary>

false true. Verification should compare the token header to a server-controlled allowlist.

</details>

### Predict the output 3

~~~js
const oldTokenRevoked = true;
const newTokenStored = true;
console.log(oldTokenRevoked && newTokenStored ? "rotated" : "partial");
~~~

<details><summary>Answer</summary>

rotated. These state changes must be committed in one database transaction; otherwise a crash can leave a partial rotation.

</details>

### Runnable experiment

<!-- source-file: solutions/ch21/examples/security/run.ts -->
~~~ts
const userInput = "__proto__";
const allowedKeys = new Set(["name", "currency"]);
console.log("prototype key allowed", allowedKeys.has(userInput));

const retryable = new Set([408, 425, 429, 500, 502, 503, 504]);
console.log("429 retryable", retryable.has(429));
console.log("400 retryable", retryable.has(400));
~~~

Expected output:

~~~text
prototype key allowed false
429 retryable true
400 retryable false
~~~

Why it works this way: an allowlist rejects unknown keys instead of merging attacker-controlled property names into a privileged object. Retry policy is also explicit and finite rather than “retry every failure.”

> **Interview Question** Why use Argon2id rather than SHA-256 for passwords? **Model answer:** SHA-256 is designed to be fast, enabling cheap offline guesses. Argon2id is deliberately expensive and memory-hard, raising the cost of each guess.

> **Interview Question** Is a JWT encrypted? **Model answer:** Common signed JWTs are readable by whoever holds them; the signature detects tampering but does not hide claims.

> **Interview Question** What does refresh-token rotation protect against? **Model answer:** Reuse of a stolen token can be detected after its first successful use, allowing the server to revoke the token family.

## Browser security: cookies, CSRF, and XSS

Cookie sessions should use Secure, HttpOnly, and a deliberate SameSite policy. HttpOnly blocks ordinary page JavaScript from reading the cookie, but does not stop a cross-site request from being sent in all cases. CSRF defenses are needed when browsers automatically attach credentials; use SameSite and a validated anti-CSRF token or an origin check appropriate to the application.

XSS lets attacker-controlled script run in the trusted page origin. Escape output in the correct context, avoid dangerous HTML insertion, use a restrictive Content-Security-Policy, and never treat a JWT stored in JavaScript-accessible storage as protected from XSS. CORS controls whether browser scripts can read cross-origin responses; it is not an authorization mechanism.

## JavaScript-specific attacks

Prototype pollution occurs when attacker-controlled property paths mutate shared prototypes or later configuration. Reject dangerous keys, use schema parsers, and avoid unsafe recursive merges. ReDoS uses a pathological string and regular expression to consume CPU; bound input length and avoid ambiguous nested quantifiers. eval, Function, and unsafe deserialization turn data into code or privileged object graphs. Path traversal escapes an intended directory using segments such as ../. SSRF tricks a backend into making requests to internal services or cloud metadata endpoints; validate scheme, hostname, resolved IP range, redirects, and destination again at connection time.

> **Warning** A URL hostname check done before DNS resolution can be bypassed by DNS rebinding. SSRF defenses must account for resolved addresses and redirects, and may need network-level egress policy.

### Task: JavaScript attack review

Review a parser for prototype pollution, a user-supplied regular expression for ReDoS, a path join for traversal, and a URL fetch for SSRF. For each, name attacker input and the blocking boundary. Difficulty: Hard. Reference: [JavaScript attack review](../../solutions/ch21/tasks/javascript-attacks.md).

## Authorization, rate limits, and secrets

Authentication answers who the principal is; authorization answers whether that principal may perform this action on this tenant and resource. RBAC grants capabilities by role. ABAC checks attributes such as tenant, ownership, account state, or transaction amount. Both require server-side facts. Do not accept an admin role from a request body.

Rate limits should cover login, refresh, expensive reports, webhook registration, and money-moving endpoints. Bound request sizes and set timeouts. Keep keys outside source control, rotate them with a planned overlap period, and audit secret access. Run npm audit, but review the advisory and dependency path instead of applying force upgrades blindly.

## Chapter project: authentication and security boundaries

Complete the [project specification](../../solutions/ch21/project/README.md). The reference solution tests Argon2id hashing and jose token verification; database-backed refresh-token rotation remains a project extension.

## Recap

- Passwords need a slow, memory-hard password hash such as Argon2id.
- Signed JWT claims are not secret; pin algorithms and verify claims.
- Store refresh-token digests, rotate on use, and detect replay by family.
- Cookies, CSRF, XSS, CORS, authentication, and authorization solve different problems.
- Treat object keys, regexes, paths, serialized data, and outbound URLs as attack surfaces.
- Rate-limit expensive operations and bound request sizes and time.
- Keep secrets out of logs and source control; review dependency advisories.

## Self-check quiz

1. Why is password hashing deliberately expensive?
2. What must a JWT verifier check besides parsing the payload?
3. When does CSRF matter for cookie-backed authentication?
4. Why can a regular expression be a denial-of-service risk?
5. Why can a hostname allowlist alone be insufficient against SSRF?

<details><summary>Answers</summary>

1. It raises the cost of each offline password guess after a database leak.
2. Signature, an explicit algorithm allowlist, issuer/audience as applicable, expiry, and application-specific claims.
3. When the browser automatically attaches credentials to an attacker-triggered request.
4. Some backtracking patterns can take exponential time on carefully chosen input.
5. DNS resolution and redirects can lead to private or metadata IP addresses despite an initially allowed hostname.

</details>

## Further reading

- [OWASP Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html), [Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html), and [Node.js Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Nodejs_Security_Cheat_Sheet.html).
- [jose](https://github.com/panva/jose), [node-argon2](https://github.com/ranisalt/node-argon2), and [OWASP SSRF Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html).
- [MDN CORS](https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS), [cookies](https://developer.mozilla.org/en-US/docs/Web/HTTP/Cookies), and [Content Security Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP).
- [Express 5](https://expressjs.com/en/5x/api.html), [TypeScript Handbook](https://www.typescriptlang.org/docs/handbook/intro.html), Node docs, javascript.info, and the ECMAScript specification.
