# Chapter 19: Structured Output and Tool Use

## Title and Overview

**Should a program carry out a request just because a model wrote it correctly?**

A model can return valid JSON, a text format for structured data, and still name the wrong invoice. A program needs to check both the fields and the caller’s permission.

- **Try this:** Compare a proposed action with the allowed fields, the original evidence and any required approval.
- **What success looks like:** You can reject an unsafe request before it changes a record.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Define and validate a strict output schema, including types, required fields, enums, bounds, and unknown keys.
- Handle malformed or incomplete output with bounded repair/abstention rather than trusting text.
- Design tool contracts with least privilege, argument validation, bounded execution, and clear errors.
- Make retries and effects idempotent and auditable.
- Require human approval before consequential actions and prevent model text from granting authority.

## Concept 1: Treat structured output as untrusted input

### Mental model

Suppose a model replies with an invoice number and an amount. Can your code read the reply? Are the required fields present and of the right type? Does that invoice exist, and may this user see it? Check each question separately before acting.

**Diagram 19.1 — Parsing is followed by schema and evidence validation.**

```mermaid
flowchart LR
    M[Model text] --> P[Parse JSON]
    P -->|invalid| R[Bounded repair or abstain]
    P -->|valid syntax| S[Schema validation]
    S -->|valid| E[Evidence/reference validation]
    S -->|invalid| R
    E -->|supported| O[Typed application object]
    E -->|unsupported| H[Reject and review]
```

#### Monday at the customer — fictional composite

Ledgerly's summary response includes an `adjustment_amount` field even though the requested contract only allows exception IDs and reasons.

- **Tempting wrong move:** ignore the extra field and continue.
- **Better move:** Reject the unknown key, preserve safe diagnostics, and ask whether the prompt/schema needs an explicit change. A versioned approved schema that adds a field with defined authority and tests would change the contract, not justify accepting it implicitly.

### Tradeoffs

| Validation | Choose it when | Cost if wrong |
|---|---|---|
| Strict schema | Downstream behavior depends on exact shape | Legitimate version changes need coordinated rollout |
| Coercion | A narrow documented representation variant is safe | Permissive coercion can hide type/meaning errors |
| Bounded repair | A known syntax defect can be corrected safely | Repair can alter intent or loop without bound |
| Abstention | Evidence or structure remains invalid | More human review but less false confidence |

### Failure walkthrough

- **What you notice:** a downstream tool receives malformed or unsupported fields.
- **What to check:** parse/schema/reference validation fails.
- **Possible cause:** raw model output was treated as trusted typed data.
- **How to recover:** reject before side effects, retain request/version and error category, and return a clear validation result.
- **How to prevent a repeat:** strict schema tests, versioning, and bounded repair/abstention. A documented output contract and representative failure cases inform whether repair is appropriate.

> **Common misconceptions**
>
> - JSON syntax does not guarantee schema compliance or factual correctness.
> - A schema-valid ID may still refer to evidence the caller is not allowed to access.
> - “Repair” is not permission to invent missing fields.

**Runnable lab:** `labs/ch19-structured-tools/` validates synthetic JSON output against an explicit local schema.

<details><summary>Interview questions and model answers — structured output</summary>

1. **What does schema validation prove?** That selected structural constraints pass; it does not prove claims are supported or authorized.
2. **When do you repair malformed output?** Only for a narrow known defect with bounded attempts and validation afterward; otherwise reject/abstain.
3. **Why reject extra fields?** They can introduce unsupported intent or become silently accepted as the contract evolves.

</details>

### Exercise 1: Review a proposed JSON contract

Complete [Exercise 1: Review a proposed JSON contract](../../exercises/ch19/schema.md). [Model answer](../../solutions/ch19/exercise-schema.md).

## Concept 2: Expose narrow, validated tools

### Mental model

**Think about this:** Could a tool that reads one invoice replace a tool that accepts any database query?

Think of a tool as a small door into the application. Write down what it can read or change, what information it accepts and how much work it can do. Before using it, the application checks the user’s permission. Treat values suggested by the model as untrusted until the checks pass.

**Diagram 19.2 — The application validates and authorizes before dispatch.**

```mermaid
flowchart LR
    U[User request] --> M[Model proposes tool + args]
    M --> V[Schema and allowlist validation]
    V --> A[Application authorization]
    A -->|allowed| B[Bounded tool execution]
    A -->|denied| D[Clear denial]
    B --> L[Audit result and safe error]
```

#### Monday at the customer — fictional composite

The model proposes a query over every invoice because a requested record is absent.

- **Tempting wrong move:** expose a generic SQL tool.
- **Better move:** Provide only a narrow lookup by approved invoice ID, validate format and caller scope, cap result size, and return no raw secrets. If broader access is needed, a customer owner must approve a separate capability and scope.

### Tradeoffs

| Tool design | Choose it when | Cost if wrong |
|---|---|---|
| One-purpose tool | The task needs a specific lookup or action | You may need another tool for another task |
| Tool that accepts any SQL | Avoid for ordinary application work | It can expose too much data or run an expensive query |
| Read-only tool | Looking up information is enough | It cannot save an approved change |
| Limit result size | Every tool that returns a list | Tell the user if the list was shortened |

### Failure walkthrough

- **What you notice:** a tool returns records outside the requester's scope.
- **What to check:** audit shows requested ID/scope differs from result authorization.
- **Possible cause:** app trusted model arguments or omitted authorization.
- **How to recover:** stop the tool path, revoke or narrow capability as directed, notify owner, and preserve sanitized audit.
- **How to prevent a repeat:** allowlist, server-side auth, result-scope check, and adversarial tests. An approved identity/resource policy defines the correct authorization behavior.

> **Common misconceptions**
>
> - A prompt saying “only use this tool safely” is not an authorization control.
> - Read-only tools can still expose sensitive data or cause resource exhaustion.
> - Tool error strings should not leak stack traces, secrets, or hidden records.

**Checkable artifact:** `solutions/ch19/tool-contract.json` records the read-only lookup capability and bounds.

<details><summary>Interview questions and model answers — tool contracts</summary>

1. **What validates a tool call?** Allowlisted tool name, strict arguments, caller/resource authorization, bounds, and result-scope validation.
2. **Why not expose arbitrary SQL?** It expands data access and resource risk beyond a specific task and is hard to audit safely.
3. **What should a tool error reveal?** A safe actionable category and correlation reference, not secrets or unrestricted internal details.

</details>

### Exercise 2: Narrow a tool capability

Complete [Exercise 2: Narrow a tool capability](../../exercises/ch19/tool.md). [Model answer](../../solutions/ch19/exercise-tool.md).

## Concept 3: Gate effects, retries, and approvals

### Mental model

**Think about this:** If the amount changes after approval, which decision must be made again?

Before software changes an invoice or payment, get approval from the required person. Give the request a unique action ID so a retry can find the first attempt instead of applying it twice.

Show the proposed change before saving it. Just before the change, check that the record and approval are still current. Record who approved the action and how to undo it. Stop if any check is unavailable.

**Diagram 19.3 — A model proposal is not an approved action.**

```mermaid
flowchart TD
    P[Validated proposal] --> H[Human review with evidence]
    H -->|approve exact scope| C[Revalidate current state and authority]
    H -->|reject or timeout| S[No side effect; record decision]
    C -->|valid and idempotent| E[Execute once]
    C -->|stale or unauthorized| S
    E --> A[Audit and verify result]
```

#### Monday at the customer — fictional composite

The model proposes a payment adjustment and a user clicks approve on a summary screen.

- **Tempting wrong move:** execute the serialized proposal without checking current amount, source IDs, or approval scope.
- **Better move:** Present exact change and evidence, bind approval to that action/version, revalidate state and authorization, then execute idempotently and verify. A customer policy may prohibit this action entirely; that policy overrides model output.

### Tradeoffs

| Control | Choose it when | Cost if wrong |
|---|---|---|
| Human approval | Financial, access, or irreversible effect | Added latency and approver workload |
| Idempotency key | Retries or ambiguous outcomes are possible | Incorrect key can suppress legitimate distinct actions |
| Revalidation before effect | State/permissions may change after proposal | Requires extra read and may cause stale proposals to be rejected |
| Compensating action | Effect can be reversed under a defined process | Compensation may not restore every downstream consequence |

### Failure walkthrough

- **What you notice:** the same adjustment executes twice after a timeout.
- **What to check:** repeated action ID or duplicate ledger effect.
- **Possible cause:** retry occurred without idempotent action state.
- **How to recover:** stop further writes, reconcile with the owner, and apply approved compensation only through the customer process.
- **How to prevent a repeat:** proposal/action IDs, exact-scope approval, durable idempotency, and post-write verification. A verified downstream idempotency contract can alter retry handling but must be tested.

> **Common misconceptions**
>
> - Human approval of a summary is not approval of an unstated or changed payload.
> - Exactly-once tool invocation cannot be assumed across network and storage boundaries.
> - An audit log does not make an unauthorized action acceptable.

**Runnable lab:** the local capability simulator rejects unapproved mutations and duplicate action IDs.

<details><summary>Interview questions and model answers — effects and approval</summary>

1. **What must approval bind to?** Exact action, target IDs, values, evidence, version, approver, and validity/current-state check.
2. **What is an idempotency key for?** Making a repeated request with the same action identity avoid a second effect.
3. **What happens on approval timeout?** No side effect; record pending/expired state and follow the owner escalation process.

</details>

### Exercise 3: Design an approval boundary

Complete [Exercise 3: Design an approval boundary](../../exercises/ch19/approval.md). [Model answer](../../solutions/ch19/exercise-approval.md).

## Mid-chapter Exercises

### Exercise 4: Diagnose a malformed tool result

Complete [Exercise 4: Diagnose a malformed tool result](../../exercises/ch19/result.md). [Model answer](../../solutions/ch19/exercise-result.md).

## Chapter Project: Validated output and scoped tool simulator

### Overview and learning goals

Implement a local deterministic output validator and read-only lookup tool with an approval-gated mutation simulator.

### Customer context

Fictional Ledgerly wants exception summaries and may later propose a financial adjustment. No external model or customer database is used. Use synthetic IDs and a deterministic stub response.

### Functional requirements

1. Parse and validate exact response keys/types/enums and evidence IDs.
2. Expose a read-only bounded lookup with argument and authorization checks.
3. Reject unknown tool, oversized/unscoped results, malformed arguments, and unsupported references.
4. Require exact human approval before simulated mutation; revalidate scope and reject duplicate action ID.
5. Emit safe errors and audit records without secrets or raw unrestricted data.

### Non-functional requirements

Offline, deterministic, standard-library, no real effects, bounded calls/results, clear no-approval behavior, and safe logs.

### Deliverables and exact file tree

```text
solutions/ch19/
  tool-contract.json
  decision-record.md
  exercise-schema.md
  exercise-tool.md
  exercise-approval.md
  exercise-result.md
  simulator.py
  expected-output.txt
labs/ch19-structured-tools/
  README.md
  simulator.py
  expected-output.txt
  check.py
  tests/test_simulator.py
```

### Step-by-step guide

1. Define strict output and tool schemas with explicit evidence references.
2. Validate JSON syntax, schema, and reference authorization separately.
3. Implement a narrow read-only function and safe error categories.
4. Keep proposal and mutation separate; bind approval to exact action ID/payload.
5. Add idempotency and revalidation before the simulated effect.
6. Run positive and adversarial cases and review audit output.

### Acceptance criteria

```bash
python labs/ch19-structured-tools/simulator.py
python -m unittest discover -s labs/ch19-structured-tools/tests -v
python labs/ch19-structured-tools/check.py solutions/ch19
```

Expected output matches the checked-in file. Tests cover schema errors, unknown IDs/tools, unapproved action, duplicate action, and safe audit result.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Trusts model text | Some checks | Schema and authority separated | Failure/evidence boundaries explicit |
| Scope/correctness | Arbitrary tool access | Basic allowlist | Narrow validated contract | Bounded retries and stale-state rejection |
| Data handling | Broad/raw exposure | Partial minimization | IDs and scope validated | Safe audit and error redaction |
| Reliability/security | No approval/idempotency | Approval vague | Exact approval and duplicate protection | Recovery and compensation ownership clear |
| Communication/handover | Errors hidden | Generic error | Actionable status and owner | Reviewer/operator can audit full decision |

### Self-review checklist

- Empty, late, duplicate, and malformed output?
- Who reviews a consequential proposal at 3 a.m.?
- What if access is lost after approval but before execution?
- Can a duplicate action be safely rejected or compensated?
- Who owns tool scope, approval policy, and audit retention?

### Stretch goals

1. Add bounded repair for one explicitly defined malformed response and test repair exhaustion.
2. Add per-user resource authorization to the lookup simulator.
3. Add an audit chain that links proposal, approval, execution, and verification IDs.

### Reference solution

See `solutions/ch19/`.

## Recap

- Parse and validate output before use; syntax is only the first gate.
- Validate evidence references and caller authorization separately.
- Expose narrow tools with bounded inputs, results, time, and safe errors.
- Keep proposals separate from consequential execution.
- Bind approval to exact scope and protect retries with idempotency and revalidation.

## Self-check Quiz

1. What does strict JSON schema validation establish?
2. Who authorizes a model-proposed tool call?
3. What should happen if a tool argument references an unknown invoice?
4. What must approval bind to for a financial effect?
5. A request times out after a possible write. What should a retry use?

<details><summary>Show quiz answers</summary>

1. Selected structure/type constraints pass; factual support and permission still need separate checks.
2. The application enforces caller identity and policy; model text grants no authority.
3. Reject it with a safe error and record a sanitized audit event; do not broaden lookup.
4. Exact action/target/value, evidence, version, approver, and current-state validation.
5. The same durable idempotency/action ID, after checking outcome/state, so it cannot repeat an effect.

</details>

## Further reading

- [LLM safety and provider-claim discipline](../../SOURCES.md#ai--llm).
- [Local deterministic LLM boundary](../../world/README.md#frozen-world-interface-v1).
