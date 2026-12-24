# Chapter 12: Integration Patterns

## Title and Overview

**Should you fetch updates or wait for the source to send them?**

An integration moves data between systems. You might ask periodically for updates, receive an event when a payment changes, or collect a complete file at close.

- **Try this:** Ask when the customer needs the data and how the source identifies a complete delivery.
- **What success looks like:** You can choose a delivery method and explain how to handle a missing or repeated message.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Choose between REST, GraphQL, SOAP, webhooks, file drops, queues, CDC, polling, and push using operational constraints.
- Explain pagination, authentication, rate limits, ordering, duplicate delivery, and recovery state.
- Define how an integration distinguishes complete, partial, delayed, and rejected work.
- Separate sandbox evidence from production readiness and request an approved test path.
- Build replay-safe webhook and complete-file handling with observable failure paths.

## Concept 1: Select a protocol by contract and ownership

### Mental model

A protocol sets rules for exchanging messages. It cannot tell you whether a payment is final. Ask who sends the update, who checks it, how quickly it must arrive and how the receiver will know if one is missing. Then choose a way to send it.

**Diagram 12.1 — A source contract and recovery need drive protocol choice.**

```mermaid
flowchart LR
    N[Need and owner] --> C{Source contract}
    C -->|Request and response| A[REST, GraphQL, or SOAP]
    C -->|Producer event| W[Webhook or queue]
    C -->|Scheduled export| F[Managed file drop]
    C -->|Change log| D[CDC feed]
    A --> R[Validate and record state]
    W --> R
    F --> R
    D --> R
```

#### Monday at the customer — fictional composite

Ledgerly asks for “real-time” payment visibility.

- **Tempting wrong move:** choose GraphQL because a dashboard team uses it.
- **Better move:** First establish freshness, source ownership, delivery guarantee, replay needs, and support path. If the approved export is complete, has control totals, and arrives within the business window, batch may meet the need with simpler recovery. Evidence of a strict freshness requirement and a supported event feed could change the recommendation.

### Tradeoffs

| Pattern | Useful when | Cost if chosen incorrectly |
|---|---|---|
| REST | Resource operations and HTTP conventions fit the source contract | Too many calls or incorrect pagination/version assumptions |
| GraphQL | The service supports schema-driven field selection for the consumer | Expensive/unbounded selections or schema assumptions burden the service |
| SOAP | Existing enterprise contract and tooling require XML messages | Namespace, fault, or contract-version handling is missed |
| CDC | A governed change log has documented retention and cursor semantics | Snapshot, deletes, ordering, or schema evolution are misunderstood |

### Failure walkthrough

- **What you notice:** records arrive but totals disagree.
- **What to check:** missing pages, unhandled tombstones, partial-file markers, or changed schema.
- **Possible cause:** design relied on the protocol label rather than completeness/version semantics.
- **How to recover:** do not publish the run as complete; preserve cursor/file identity and compare counts and versions with the owner.
- **How to prevent a repeat:** record pagination, ordering, deletion, schema-change, and completion behavior. A documented atomic snapshot or stable cursor can change the recovery design.

> **Common misconceptions**
>
> - REST, GraphQL, and SOAP do not guarantee a particular security or reliability level.
> - CDC is a change feed with state and retention rules; it is not automatically a complete current-state snapshot.
> - A successful HTTP response does not prove every relevant business record arrived.

**Checkable artifact:** `solutions/ch12/protocol-decision.md` records options, assumptions, and reversal evidence.

<details><summary>Interview questions and model answers — protocol selection</summary>

1. **When might a scheduled file be preferable to an API?** When the source provides an approved complete export, freshness permits batch timing, and operators can verify file identity and controls.
2. **What must you learn before consuming CDC?** Snapshot semantics, offset ownership, ordering scope, retention, tombstones, schema evolution, and replay procedure.
3. **What do REST, GraphQL, and SOAP still need in common?** Documented auth, limits, version behavior, errors, and completeness semantics.

</details>

### Exercise 1: Choose an integration pattern

For nightly ledger reconciliation, the source offers signed complete files with control totals. Recommend an initial pattern and list evidence that could change it. Include freshness, owner, replay, and failure recovery. A good answer ties the choice to source guarantees and names unresolved questions. **Medium.** Hint: begin with the supported contract. [Model answer](../../solutions/ch12/exercise-pattern.md).

## Concept 2: Design delivery, state, and recovery

### Mental model

**Think about this:** If the same delivery arrives twice, which value tells you it is a repeat?

With polling, your program asks for updates again and again. With push, the other program sends a message when something changes. A webhook is a message sent over HTTP. A queue holds messages for another program to collect. A file transfer moves a group of records. None proves that every record arrived: agree how to detect a missing or repeated item.

**Diagram 12.2 — Delivery requires an explicit durable checkpoint and duplicate policy.**

```text
Poll: read cursor -> validate page -> persist checkpoint
Push: authenticate -> deduplicate -> durably accept -> acknowledge
File: observe candidate -> verify completion -> validate -> commit run
Queue/CDC: read offset -> apply repeat-safe change -> commit offset
```

#### Monday at the customer — fictional composite

Ledgerly's webhook sends the same `payment.updated` event twice after an ambiguous timeout.

- **Tempting wrong move:** assume exactly-once delivery and apply both.
- **Better move:** Confirm a stable event identity, make processing repeat-safe, and persist dedupe state before acknowledging according to the agreed contract. Provider evidence about event IDs and retry windows informs the design, while consumer safeguards still matter.

### Tradeoffs

| Pattern | Useful when | Cost if chosen incorrectly |
|---|---|---|
| Polling | A cursor/bounded query exists and periodic freshness is acceptable | Wasteful calls, missed changes, or quota exhaustion |
| Webhook/push | Low-latency notification is useful and inbound delivery is supported | Endpoint availability, authentication, duplicates, and replay add obligations |
| Queue | Buffering and decoupled processing are needed under a broker contract | Lag, poison messages, retention, and offset operations need owners |
| File drop | Source publishes complete bounded files and freshness permits it | Partial writes, late arrivals, collisions, and replay ambiguity |
| Streaming | Continuous processing is required and operators can manage offsets/lag | Backfill and state recovery become more complex |

### Failure walkthrough

- **What you notice:** a file is ingested twice or an event disappears after acknowledgment.
- **What to check:** duplicate business keys, cursor gaps, or source/sink count mismatch.
- **Possible cause:** acknowledgment, checkpoint, and durable processing were ordered incorrectly.
- **How to recover:** pause publication; retain source identity; reconcile accepted/rejected records; replay only through a repeat-safe path.
- **How to prevent a repeat:** specify acknowledgment timing, dedupe key, durable checkpoint, retention, and manual replay owner. Documented retry windows and atomic publication behavior may refine this process.

> **Common misconceptions**
>
> - “Exactly once” at one boundary does not prove exactly-once business effects end to end.
> - A file appearing in a directory does not prove it is complete.
> - Push reduces polling traffic but adds inbound availability and replay obligations.

**Runnable lab:** `labs/ch12-integration/` checks a sample webhook signature, timestamp and repeated event ID, plus a file’s supplied completion flag, hash and row count. It does not run a network service. The event-ID set exists only in memory, and the file-complete flag is trusted input: the lab does not save deduplication state across restarts or authenticate the file producer.

<details><summary>Interview questions and model answers — delivery semantics</summary>

1. **Why can a webhook arrive more than once?** Sender retries after a missing or ambiguous acknowledgment; consumers need deduplication and repeat-safe work.
2. **When is a file ready?** After the agreed completion signal and content/manifest checks pass; a stable filename is insufficient.
3. **What state should a poller persist?** Source cursor, validated run identity, downstream commit state, and an explicit replay rule.

</details>

### Exercise 2: Define webhook acknowledgment

Write receive/process/ack steps for a duplicate event and downstream database outage. State what is durable before acknowledgment and what operators see. A good answer distinguishes transport acceptance from committed business completion. **Hard.** Hint: an acknowledgment needs a precise meaning. [Model answer](../../solutions/ch12/exercise-webhook.md).

## Concept 3: Operate API limits, auth, and environment boundaries

### Mental model

**Think about this:** If the provider limits requests, how long can you wait before the report becomes stale?

Check how the service signs you in, divides results into pages, limits requests, reports timeouts and changes versions. Follow its instructions to get every page, and set a limit on the total work. Keep credentials out of logs. A test service may have different data and access from production. Ask the service owner to check the real environment before release.

**Diagram 12.3 — Sandbox evidence contributes to readiness; it does not grant production access.**

```mermaid
flowchart LR
    D[Documented contract] --> S[Sandbox test]
    S --> E[Evidence and gaps]
    E --> O[Customer approval]
    O -->|Approved window| P[Production validation]
    O -->|Pending or denied| L[Continue local or sandbox work]
    P --> H[Monitoring and handover]
```

#### Monday at the customer — fictional composite

Sandbox tests return two pages and no rate-limit response.

- **Tempting wrong move:** infer the production request budget and data shape.
- **Better move:** Record what was actually tested, ask the service owner about limits and environment differences, and keep production behind approval. An owner-confirmed parity statement may reduce uncertainty; it does not remove change-window approval.

### Tradeoffs

| Choice | Useful when | Cost if chosen incorrectly |
|---|---|---|
| Opaque cursor pagination | Contract defines stable continuation and ordering | Arithmetic page reconstruction can skip or repeat rows |
| Documented rate-limit handling | Service defines quota and retry guidance | Immediate retries amplify throttling or violate policy |
| Sandbox validation | Safe contract and workflow tests are available | False confidence if differences are undocumented |
| Production read-only canary | Customer approves narrow observable validation | Unbounded probing can cause impact and breach change control |

### Failure walkthrough

- **What you notice:** sandbox passes but a production import is incomplete.
- **What to check:** differing permissions, schema, page size, quota behavior, or count gaps.
- **Possible cause:** assumptions were promoted to facts without parity evidence.
- **How to recover:** stop declaring success, preserve cursor and sanitized metadata, and ask the customer owner to compare environments.
- **How to prevent a repeat:** maintain an environment-difference checklist and approval gate. Current owner documentation or an approved test window can resolve individual gaps.

> **Common misconceptions**
>
> - Sandbox success is evidence about the sandbox behavior exercised.
> - Authentication success does not prove authorization for later pages or resources.
> - Pagination and rate limits are correctness concerns, not performance polish.

**Checkable artifact:** `solutions/ch12/environment-readiness.md` separates observed evidence from open production gates.

<details><summary>Interview questions and model answers — API operations</summary>

1. **How do you avoid missing rows across pagination?** Follow the documented cursor, validate pages, persist progress after durable processing, and verify terminal counts/control evidence.
2. **What do you do on a rate-limit response?** Follow documented guidance within a bounded deadline, then stop and escalate if the budget expires.
3. **What does sandbox testing prove?** Only behavior exercised there; it does not establish production parity, authorization, limits, or approval.

</details>

### Exercise 3: Review a sandbox claim

A team says, “The sandbox passed, so production is ready.” Write a review naming evidence gaps and the next safe gate. Cover auth, pagination, limits, and stop/rollback behavior. A good answer distinguishes observations from assumptions and names the customer approver. **Medium.** Hint: a successful test has a bounded scope. [Model answer](../../solutions/ch12/exercise-sandbox.md).

## Mid-chapter Exercises

### Exercise 4: Diagnose partial delivery

An overnight file has a valid header and most expected rows but no completion manifest. State whether it can be published, required evidence/owner, and safe retry behavior. A good answer rejects “looks complete” as proof and preserves the source identity. **Medium.** Hint: identify the producer's completion signal. [Model answer](../../solutions/ch12/exercise-partial.md).

## Chapter Project: Integration contract and local boundary validators

### Overview and learning goals

Create a protocol decision packet and validators that demonstrate safe webhook and file-drop handling.

### Customer context

Fictional Ledgerly needs payment updates for reconciliation. Source protocol, provider, production limits, and approval are unknown. Use synthetic requests and a synthetic signing key. No external connection is allowed.

### Functional requirements

1. Document protocol choices, provisional recommendation, assumptions, owner questions, and evidence that could change the choice.
2. Verify webhook signature and timestamp before accepting event data; reject replayed event IDs.
3. Accept a file only if its completion marker matches content digest and row count.
4. Separate sandbox observations from production authorization and readiness.
5. Test valid inputs, invalid signature, stale timestamp, duplicate event, missing completion, and digest mismatch.

### Non-functional requirements

Offline and deterministic, with no real secrets or customer data. The validators are pure functions and start no network listener. The webhook duplicate set is in memory only; the file-complete flag is an input, not proof from an authenticated producer. The project does not test durable deduplication, atomic database writes, or producer authentication.

### Deliverables and exact file tree

```text
solutions/ch12/
  protocol-decision.md       # pattern options and provisional decision
  environment-readiness.md   # observed sandbox evidence and production gates
  exercise-pattern.md        # Exercise 1 model answer
  exercise-webhook.md        # Exercise 2 model answer
  exercise-sandbox.md        # Exercise 3 model answer
  exercise-partial.md        # Exercise 4 model answer
  receiver.py                # reference validation functions
  expected-output.txt        # exact deterministic demo output
labs/ch12-integration/
  README.md                   # setup, safety, commands, acceptance
  receiver.py                # runnable validator and demo
  expected-output.txt        # expected stdout
  tests/test_receiver.py     # positive and negative cases
```

### Step-by-step guide

1. Record source guarantees and unknowns in the decision artifact.
2. Define the synthetic event signature and file completion metadata.
3. Verify event authentication and freshness before accepting event content.
4. Track event IDs and reject duplicates; define the meaning of acceptance.
5. Verify file digest, row count, and completion marker before returning accepted rows.
6. Run tests and state exactly what local results do and do not prove.

### Acceptance criteria

```bash
python labs/ch12-integration/receiver.py
python -m unittest discover -s labs/ch12-integration/tests -v
python labs/ch12-integration/check.py solutions/ch12
```

Demo stdout must match `labs/ch12-integration/expected-output.txt`. Tests cover all required negative cases. The reference packet passes its checker.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Picks by familiarity | Names some constraints | Ties choice to contract and freshness | States evidence that could reverse the decision |
| Scope and correctness | No replay/completion behavior | Basic checks | Signature, replay, and completion validation | Failure state preserves safe recovery evidence |
| Data handling | Publishes partial input | Detects some errors | Rejects incomplete/mismatched input | Source identity and outcome are auditable |
| Reliability and security | Unbounded or secret-leaking | Some validation | Offline, bounded, synthetic tests | Clear ownership and acknowledgment semantics |
| Communication/handover | Claims production readiness | Generic caveat | Separates sandbox and approval gates | Operator evidence and open questions are clear |

### Self-review checklist

- What happens for empty, late, duplicate, malformed, or partial delivery?
- Who responds to replay or backlog at 3 a.m.?
- What if signing credentials rotate or access is revoked mid-run?
- How do you stop and roll back incomplete publication?
- Which claims are sandbox observations, and who owns production approval?

### Stretch goals

1. Add a local paginated REST client that follows opaque cursors and enforces a deadline.
2. Add a local queue model with visibility timeout, poison-message quarantine, and bounded replay.
3. Add an unknown-schema-version test that preserves the synthetic source fixture and fails visibly.

### Reference solution

See `solutions/ch12/receiver.py` and the packet artifacts in `solutions/ch12/`.

## Recap

- Choose patterns from source contracts, freshness, ownership, and recovery needs.
- Make completeness, cursor, acknowledgment, and duplicate behavior explicit.
- Treat deliveries as duplicate/partial until the contract establishes guarantees.
- Follow documented auth, pagination, and rate limits with bounded work.
- Report sandbox evidence separately and require approval for production validation.

## Self-check Quiz

1. A webhook arrives twice after a sender timeout. What must the consumer provide?
2. A file has no completion signal but appears idle. May it be published as complete?
3. What should happen when pagination returns an unknown cursor shape?
4. Does a successful sandbox test authorize production use?
5. A downstream store is unavailable after webhook verification. What must be decided before acknowledgment?

<details><summary>Show quiz answers</summary>

1. A documented deduplication and repeat-safe strategy based on stable event identity.
2. No; wait for agreed completion evidence and validate control metadata.
3. Stop safely, preserve cursor and sanitized evidence, and confirm contract change with the owner.
4. No; it proves only tested sandbox behavior and grants no production access.
5. Whether durable processing or durable queueing occurred; acknowledgment must not imply uncommitted business completion.

</details>

## Further reading

- [HTTP Semantics and rate-limit status references](../../SOURCES.md#engineering-and-integration).
- [Frozen local mock API contract](../../world/README.md#frozen-world-interface-v1).
