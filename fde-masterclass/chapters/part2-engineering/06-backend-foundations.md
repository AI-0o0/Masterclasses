# Chapter 6: Backend Foundations for Field Work

## Title and Overview

**Did the payment import really finish?**

An application programming interface (API) lets programs exchange requests and responses. A successful response may contain only the first page of payments.

- **Try this:** Find the field that tells you where the next page starts. Check what happens if a page repeats or the connection fails.
- **What success looks like:** Your reader can explain whether it has a complete result and whether another attempt is safe.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Inspect an API contract and implement bounded pagination with validation.
- Explain idempotency and decide whether a retry is safe from the operation's effects.
- Separate timeout, transport, authentication, rate-limit, and server failures in diagnostics.
- Use per-environment configuration without logging secret values.
- State health and completion checks that operators can use without overclaiming readiness.

## Concept 1: Read the contract and validate boundaries

### Mental model

An API is a way for programs to exchange requests and replies. Its contract is the instructions for using it. Check what to send, how to sign in, what fields a reply must contain and what marks the final page. Check the instructions for errors too.

**Diagram 6.1 — Validate each page before advancing the cursor.**

```mermaid
flowchart LR
    R[Request one page] --> S{HTTP status}
    S -->|401| A[Stop: authentication]
    S -->|503| B[Bounded retry]
    S -->|200| J[Parse and validate JSON]
    J --> C{Contract valid?}
    C -->|No| X[Stop: safe diagnostic]
    C -->|Yes| I[Record validated items]
    I --> P{next page?}
    P -->|Yes| R
    P -->|No| D[Complete traversal]
```

#### Monday at the customer — fictional composite

Ledgerly's course mock paginates two payments at a time. A hurried client could read page one and call the import successful. Instead, follow `next_page`, validate page shape and identifiers, and reject a v2 field rename unless the client explicitly supports it. A documented schema migration and tests for both versions can change that policy.

### Tradeoffs

| Choice | Use it when | Cost if wrong |
|---|---|---|
| Strict schema validation | Contract drift could corrupt financial interpretation | A legitimate additive field can require a deliberate update |
| Tolerate unknown fields | Contract explicitly permits additive changes | Silently assuming a required field remains equivalent can corrupt meaning |
| Cursor pagination | The API provides an opaque continuation token | Reconstructing cursors or skipping a page risks gaps |
| Page-number pagination | The documented source contract uses stable page numbers | Concurrent source changes may shift records; require a stable snapshot or deduplication strategy |

### Failure walkthrough

- **What you notice:** a run says “complete” after only one page.
- **What to check:** response includes a continuation field, while collected row count or terminal marker is absent.
- **Possible cause:** the client treats one HTTP response as the whole operation.
- **How to recover:** mark the batch incomplete and rerun from a safe checkpoint after inspecting whether any side effect occurred.
- **How to prevent a repeat:** completion requires terminal pagination and recorded page evidence. If the source offers a stable snapshot token, use it to reduce movement between pages.

> **Common misconceptions**
>
> - HTTP 200 does not prove the application payload is valid.
> - Parsing JSON does not prove required fields or meanings are correct.
> - A test fixture passing does not establish performance under production volume.

**Runnable lab:** see `labs/ch06-backend/README.md`; tests exercise pagination, schema drift, and malformed conditions.

<details>
<summary>Interview questions and model answers — contracts</summary>

1. **What do you inspect before coding a client?** Auth, limits, pagination, response/error schema, versioning, consistency, idempotency, and the data owner's meaning for each field.
2. **How do you handle a renamed amount field?** Fail safely under an unsupported contract, preserve the batch as incomplete, and add explicit version handling only after units and semantics are confirmed.
3. **How do you show an import is complete?** Record the source/version, page traversal to its terminal marker, validated item count, and the resulting checkpoint or durable output evidence.

</details>

### Exercise 1: Inspect the mock contract

List the response fields, authentication requirement, page size behavior, and v2 drift in `world/mock_api.py`. Identify a safe action for a 401 and a 503.

- **What a good answer contains:** a distinction between permission failure and temporary failure and no retry loop without a bound.
- **Hint:** inspect `do_GET` and page construction.
- **Difficulty:** Easy.
- **Model answer:** [Contract inspection](../../solutions/ch06/exercise-contract.md).

## Concept 2: Make retries bounded and effects safe

### Mental model

**Think about this:** The server saved a payment, but its reply never arrived. How could the caller find the original result?

Retry means trying the same operation again. If you only read data, a retry may be safe. If you change data, a timeout can happen after the change was saved but before the reply reached you. Trying again could save it twice. Use a request ID the server can recognize, or check the first result before retrying. Set a limit on attempts and total time.

**Diagram 6.2 — Retry decisions depend on effect and failure classification.**

```text
Failure -> classify -> read? bounded retry -> deadline/attempts -> stop with diagnostic
                  \-> write? idempotency contract -> safe repeat or reconcile before retry
```

#### Monday at the customer — fictional composite

A read request receives a deterministic 503, then succeeds. It is tempting to add an unbounded loop “until green.” Use a small attempt budget, respect retry guidance where available, and return a safe failure when exhausted. Evidence of a sustained outage or quota pressure should reduce retries and trigger escalation.

### Tradeoffs

| Policy | Use it when | Cost if wrong |
|---|---|---|
| No retry | Permanent client errors or ambiguous writes without deduplication | Transient read failures may interrupt work unnecessarily |
| Bounded immediate retry | Local deterministic transient fault and short operation | Can increase load if many clients retry together |
| Backoff with jitter | Distributed service and transient overload | Poorly chosen limits can exceed the caller's deadline |

### Failure walkthrough

- **What you notice:** a retry storm follows a service outage.
- **What to check:** rising request volume, repeated identical failures, and long-running clients.
- **Possible cause:** unbounded retries or synchronized clients.
- **How to recover:** stop automatic attempts, preserve the failed checkpoint, and resume only under an agreed rate/deadline policy.
- **How to prevent a repeat:** set maximum attempts and overall deadline, classify retryable errors, and instrument attempts without logging tokens. If `Retry-After` or quota headers are documented, honor them within the caller's deadline.

> **Common misconceptions**
>
> - “GET is always safe to retry” depends on the service contract and whether the endpoint has hidden side effects.
> - An idempotency key is useful only if the server documents and enforces its behavior.
> - Retrying a 401 does not fix missing or expired authorization.

**Runnable lab:** `labs/ch06-backend/tests/test_reader.py` verifies the bounded 503 retry count and immediate stop on 401.

<details>
<summary>Interview questions and model answers — retry and idempotency</summary>

1. **A write timed out. Do you retry?** First determine whether the server may have committed it and whether an enforced idempotency key or reconciliation lookup exists; otherwise inspect state before repeating.
2. **What should a retry policy bound?** Attempts and elapsed deadline, plus backoff and concurrency where relevant; expose exhaustion to an operator.
3. **Why not retry every 5xx forever?** Persistent failure can amplify load and consume resources while hiding a service incident.

</details>

### Exercise 2: Classify failures

For 401, 503, connection refusal, malformed JSON, and an unsupported schema version, state retry/stop behavior and a safe diagnostic.

- **What a good answer contains:** bounded retries only for eligible transient reads; no token or response-body secret logging.
- **Hint:** classification precedes retry.
- **Difficulty:** Medium.
- **Model answer:** [Failure classification](../../solutions/ch06/exercise-failures.md).

## Concept 3: Configuration, observability, and health

### Mental model

**Think about this:** The process is running. Can it read the file it needs to serve the next request?

Settings such as the service address and timeout may differ between test and production. Store secret values through the approved secret service, not in code or logs. Check required settings before work begins. “The program is running,” “the database answers” and “today’s work finished” are three different health checks.

**Diagram 6.3 — Separate configuration from code and health from completion.**

```mermaid
flowchart LR
    E[Environment configuration] --> V[Validate safe settings]
    V --> C[Client operation]
    C --> H[Health and transport evidence]
    C --> W[Validated work result]
    H --> O[Operator diagnosis]
    W --> O
```

#### Monday at the customer — fictional composite

A customer wants a support bundle and asks the FDE to include the environment dump. It is quick but could expose authorization material. Provide allowlisted diagnostic fields, redact secret values, and show the config key name rather than its value. A security-approved diagnostic schema can add fields later.

### Tradeoffs

| Practice | Use it when | Cost if wrong |
|---|---|---|
| Environment-based secret | Secret is needed at runtime and customer process permits the mechanism | Process environment inspection or crash dumps may expose it |
| Managed secret service | Customer environment provides an approved runtime identity and store | Adds dependency and access setup |
| Liveness check | Orchestrator needs to know the process is responsive | Treating it as dependency readiness can cause restart loops |
| Dependency/readiness check | Traffic should wait until a dependency is usable | Overly broad checks can make the app unavailable for unrelated operations |

### Failure walkthrough

- **What you notice:** service reports healthy while every business call gets 401.
- **What to check:** liveness is green but authorization errors are sustained.
- **Possible cause:** health is defined as process existence only and no dependency/auth diagnostic is available.
- **How to recover:** retain process health, separately report dependency/auth state without exposing secret values, and route an access request through the customer process.
- **How to prevent a repeat:** name what each check proves and who can act. If dependency health is intentionally excluded from readiness, document that boundary.

> **Common misconceptions**
>
> - A health endpoint should not echo configuration or credentials.
> - A green liveness check does not prove the latest batch is complete.
> - Secret rotation needs a documented refresh path, not only a new value.

**Runnable lab:** the reference client reads `LEDGERLY_TOKEN` from the environment and prints only a completion count or safe error code.

<details>
<summary>Interview questions and model answers — configuration and health</summary>

1. **What belongs in a safe support bundle?** Version, time window, request identifiers, sanitized error codes, and approved config state; exclude credentials and unnecessary data.
2. **What does liveness prove?** That the process responds to the check; it does not prove dependency readiness or business correctness.
3. **How do you handle an expired credential?** Stop, avoid printing it, request refresh through the approved process, and retry only after the authorized configuration is updated.

</details>

### Exercise 3: Design a safe health signal

Propose separate liveness, dependency, and batch-completion indicators for a local read-only integration.

- **What a good answer contains:** scope and limitation for each signal, no credential values, and a distinct incomplete-batch state.
- **Hint:** ask what an operator would do for each result.
- **Difficulty:** Medium.
- **Model answer:** [Health signal exercise](../../solutions/ch06/exercise-health.md).

## Mid-chapter Exercises

### Exercise 4: Review the starter

Implement `labs/ch06-backend/starter/payment_reader.py` with bounded pages, schema validation, safe diagnostics, and tests for failure behavior. Compare it with `solutions/ch06/project/payment_reader.py` after your first pass.

- **What a good answer contains:** no unbounded loop, no partial result reported as complete, and explicit rejection of unsupported schema drift.
- **Hint:** make `fetch(page)` injectable for deterministic contract tests.
- **Difficulty:** Hard.
- **Model answer:** [Payment reader reference](../../solutions/ch06/project/payment_reader.py).

## Chapter Project: Payment API reader

### Overview and learning goals

Implement a bounded reader for the local synthetic payments endpoint that produces complete-or-failed output without external effects.

### Customer context

Ledgerly asks for a read-only list of payment records from its training API. The service binds to loopback, paginates, requires a training-only bearer token, can produce deterministic 503s, and exposes a v2 field rename. No real service or data is in scope.

### Functional requirements

1. Read all v1 pages until the terminal marker with a page limit.
2. Validate JSON, required strings, integer minor-unit amounts, page size, and continuation progression.
3. Retry 503 no more than twice after the initial attempt; fail immediately on 401 and unsupported contract.
4. Collapse identical duplicate IDs and reject conflicting duplicate rows.
5. Emit one sanitized completion JSON line; on failure emit a safe code without token/body content.

### Non-functional requirements

Reliability: a partial traversal is failure. Security: loopback only, training token from configuration, no credential logging. Operability: timeout, error class, and bounded attempts. Performance: bounded response and page count; no external benchmark claim. Auditability: deterministic tests preserve contract and output.

### Deliverables and exact file tree

```text
payment_reader.py
tests/test_reader.py
```

The module exposes `read_payments(fetch)` and `fetch_local(port, token, path)`; it must not embed customer-specific matching logic or log credentials.

### Step-by-step guide

1. Define the v1 page schema and safe errors.
2. Test cursor progression and terminal completion with an injected fetch function.
3. Add bounded retry for the documented transient response only.
4. Add duplicate conflict and schema drift tests.
5. Exercise the loopback mock and compare output to the expected file.

### Acceptance criteria

```bash
python -m unittest discover -s labs/ch06-backend/tests -v
```

All five tests pass, including a real loopback contract run. Inspect that no token is printed and the suite exits when the endpoint returns unauthorized.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Contract correctness | Trusts any 200 | Validates some fields | Validates pages and termination | Handles drift and conflicts with explicit safe policy |
| Reliability | Unbounded or partial success | Bounded but unclear status | Bounded retries and complete-or-fail result | Clear deadline and recovery diagnostics |
| Security | Logs token or uses external target | Boundary incompletely enforced | Loopback and redacted output | Configuration and support diagnostics are least-privilege |
| Operability | No actionable error | Generic errors | Safe class and clear stop behavior | Operator can distinguish retry, request, and escalation |

### Self-review checklist

- What happens on empty, late, duplicate, or malformed pages?
- What should an operator do at 3 a.m. after attempts are exhausted?
- Does credential expiry stop safely, and can access be revoked?
- Is each repeated request safe according to the actual contract?
- Who owns the client after handover?

### Stretch goals

1. Add an overall deadline and backoff with deterministic injected clock/sleeper.
2. Add explicit v2 support only after confirming semantic equivalence and write tests for both contracts.

### Reference solution

See `solutions/ch06/project/payment_reader.py` and `labs/ch06-backend/tests/test_reader.py`.

## Recap

- Read the API contract before choosing a retry strategy.
- Validate page contents and terminal pagination before calling a read complete.
- Bound retries and deadlines; treat writes as uncertain until deduplicated or reconciled.
- Keep credentials in approved runtime configuration and out of logs.
- Separate liveness, readiness, and business completion claims.

## Self-check Quiz

1. What does a 200 with a v2 schema prove to a v1-only reader?
2. Why can retrying a timed-out write duplicate an effect?
3. What makes a pagination run complete?
4. Which information should a safe auth error log include?
5. Does a healthy process prove the latest batch was imported?

<details>
<summary>Show quiz answers</summary>

1. Only that an HTTP response succeeded; the application contract is unsupported until explicitly validated.
2. The server may have committed the write before the response was lost; repeat only with enforced idempotency or after reconciliation.
3. Every page passes validation and the documented terminal continuation marker is reached.
4. A safe error class, operation/context identifier, and time; never the credential value.
5. No. Process liveness, dependency readiness, and completed business work are separate signals.

</details>

## Further reading

- [Fictional mock API contract](../../world/README.md#frozen-world-interface-v1).
- [Sources and claim discipline](../../SOURCES.md). No vendor-specific behavior claims are made in this chapter.
