# Chapter 21: Agents and Workflows

## Title and Overview

**Should the software choose its own next step?**

A workflow follows steps you define. An agent can choose among actions as it learns more. For a familiar invoice check, start by writing down the decisions an analyst already makes.

- **Try this:** Identify which steps are predictable, where a choice helps and when the system must stop.
- **What success looks like:** You can set limits and require a person to approve a specific change.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Choose a deterministic workflow or agentic loop based on uncertainty and error cost.
- Model execution state, step limits, retry bounds, and terminal outcomes.
- Scope tools and validate all arguments/results independently of model text.
- Place human approvals before consequential effects and preserve auditable state.
- Explain MCP at a conceptual level while verifying server/tool trust and current implementation details.
- Define cost/step budgets and safe fallback when a model/tool is unavailable.

## Concept 1: Prefer explicit workflows for known paths

### Mental model

Draw the steps an analyst takes. If you already know the next step for every outcome, you can write those rules directly. If a model chooses the next action, give it a short list of permitted choices and a clear stopping point. Have the program check each choice.

**Diagram 21.1 — Known steps favor a workflow; dynamic choices remain bounded.**

```mermaid
flowchart LR
    R[Task and risk] --> D{Known sequence?}
    D -->|Yes| W[Deterministic workflow]
    D -->|Partly variable| A[Bounded agent decision]
    W --> V[Validate and record state]
    A --> T[Allowlisted tools and step budget]
    T --> V
    V --> H[Human approval if consequential]
```

#### Monday at the customer — fictional composite

Ledgerly wants to collect evidence, compare two invoice records, and draft an exception explanation. The tempting move is an agent with broad access that decides the entire process. Use a workflow for identity, record lookup, comparison, and report; optionally use a bounded language step for wording. If discovery shows that evidence paths vary in ways a workflow cannot represent, test a narrowly scoped decision step rather than making every action dynamic.

### Tradeoffs

| Design | Choose it when | Cost if wrong |
|---|---|---|
| Deterministic workflow | Steps and decisions are known | Less flexible for novel cases; exceptions need explicit branches |
| Bounded agent | Next step genuinely depends on varied evidence | More testing, state, latency, and tool-risk surface |
| Human-operated decision | Ambiguity or effect cost is high | Slower execution and reviewer capacity needs |
| Hybrid | Most steps are known with one bounded language choice | Boundary between deterministic and model decisions must be clear |

### Failure walkthrough

- **What you notice:** an agent repeats a tool call or wanders through irrelevant steps.
- **What to check:** repeated action IDs, growing step count, or no progress in state.
- **Possible cause:** no terminal condition, budget, or explicit state.
- **How to recover:** stop the run, persist observations/action IDs, and route to a deterministic/manual path.
- **How to prevent a repeat:** state machine, max steps, per-tool limits, progress checks, and failure injection. Evidence that the task's decision path is stable supports moving more work into workflow code.

> **Common misconceptions**
>
> - More autonomy does not mean more capability if permissions and evidence are bounded.
> - A workflow can still contain model uncertainty; name and validate that step.
> - Agent loop completion is not proof of a correct business outcome.

**Runnable lab:** `labs/ch21-agents/` implements a bounded synthetic workflow and verifies its terminal states.

<details><summary>Interview questions and model answers — workflow selection</summary>

1. **When is a workflow preferable?** The task path and decisions are known, repeatability matters, or effects have high error cost.
2. **When might an agent help?** The next safe information-gathering step varies and can be constrained, evaluated, and stopped.
3. **What remains deterministic in an agent system?** Authorization, schemas, tool allowlist, step/resource budgets, effect gates, and audit state.

</details>

### Exercise 1: Decompose an agent request

An owner asks for an agent to reconcile and update invoices. Split the request into deterministic workflow steps, optional model decisions, and approval gates. **Medium.** Hint: make all write authority explicit. [Model answer](../../solutions/ch21/exercise-decompose.md).

## Concept 2: Bound state, tools, retries, and MCP connections

### Mental model

**Think about this:** Which actions can the connected service actually perform for this caller?

Give each run an ID, a status and a step limit. Record which tools it called and how it ended. An *allowlist* is the list of tools the program may use.

Model Context Protocol (MCP) lets an application connect a model to tools or other information. The connection does not prove a tool is safe. Check who runs it, what it can do, what data it sends and which permissions it uses.

**Diagram 21.2 — State and tool authority remain application-owned.**

```text
Run state -> bounded model proposal -> allowlist/schema/auth -> tool result
    ^                                                   |               |
    +------- record result/error and next transition <--+               +-> stop at budget
```

#### Monday at the customer — fictional composite

A team proposes connecting an MCP server that exposes invoice lookup and update tools.

- **Tempting wrong move:** trust the server because the protocol is familiar.
- **Better move:** Identify server owner, transport/authentication, tool schemas, permissions, logging, data retention, and effect behavior; allow only the minimum required read tools first. A reviewed deployment and customer security approval can authorize a scoped integration, while tool names alone cannot.

### Tradeoffs

| Control | Choose it when | Cost if wrong |
|---|---|---|
| Step budget | Any loop may continue without progress | Too low can terminate useful work; too high can waste resources |
| Per-tool timeout/retry | Tool reliability varies | Retries can duplicate effects or overload a dependency |
| Run-state persistence | Work can span steps/restarts | Persisted state needs access, retention, and consistency controls |
| MCP connection | A supported shared context/tool interface fits | Server trust, version, and data-flow risks need review |

### Failure walkthrough

- **What you notice:** a server tool returns data outside the declared scope.
- **What to check:** result IDs exceed authorized set or tool schema/version differs.
- **Possible cause:** server or client trust was assumed from protocol compatibility.
- **How to recover:** stop the run, block the tool, preserve sanitized run/server/version IDs, and notify the owner.
- **How to prevent a repeat:** verify server identity, scope, schema, and result authorization on every call. Current protocol documentation and customer security review inform compatibility; neither replaces runtime checks.

> **Common misconceptions**
>
> - MCP protocol compatibility is not a security certification or trust decision.
> - Tool descriptions are not enforceable authorization by themselves.
> - Retrying a tool call is safe only if its operation and idempotency contract make it safe.

**Checkable artifact:** `solutions/ch21/tool-boundary.md` lists server/tool review and stop conditions.

<details><summary>Interview questions and model answers — state and tools</summary>

1. **What should persist for a run?** Run and version IDs, state transition, step count, tool request/result references, budget, approval, and terminal status.
2. **What is MCP?** A protocol ecosystem for connecting model clients with context/tool servers; exact behavior and security depend on implementation and configuration.
3. **How do you trust a tool server?** Verify owner/identity, transport/auth, schema, permissions, data handling, version, and result scope; keep application authorization active.

</details>

### Exercise 2: Review a tool server proposal

Write questions and a least-privilege rollout plan for a tool server offering invoice read and write operations. **Hard.** Hint: split read review from write approval. [Model answer](../../solutions/ch21/exercise-server.md).

## Concept 3: Enforce budgets, approvals, and fallback

### Mental model

**Think about this:** If the last allowed step ends before approval, what should the operator see?

Agent/workflow budgets can bound steps, time, tokens, tool calls, and retries. Budgets are scenario inputs until accepted by owners. Approval should bind to exact action and current state. On budget exhaustion, missing evidence, tool failure, or denied approval, stop and offer a safe fallback; do not silently continue through a broader tool or repeat an effect.

**Diagram 21.3 — Every path has a stop condition and a safe terminal state.**

```mermaid
flowchart TD
    S[Start with run budget] --> D[Collect/validate evidence]
    D --> B{Budget and evidence valid?}
    B -->|No| F[Deterministic/manual fallback]
    B -->|Yes, read task| R[Return cited result]
    B -->|Yes, consequential proposal| H[Human approval]
    H -->|Approved and revalidated| E[Idempotent execution]
    H -->|Denied/timeout| F
    E --> V[Verify and audit]
```

#### Monday at the customer — fictional composite

The workflow exhausts its step budget while searching for a payment reference.

- **Tempting wrong move:** raise the cap automatically.
- **Better move:** Stop, return the evidence collected and missing field, and route the case to a reviewer. If a measured evaluation shows the budget is routinely too small for a defined safe task, the owner can revise it after testing cost and failure behavior.

### Tradeoffs

| Policy | Choose it when | Cost if wrong |
|---|---|---|
| Hard stop at budget | Safety/cost boundary must be guaranteed | Work may need a human continuation path |
| Deterministic fallback | Core facts can be produced without model/tool completion | Reduced language convenience must be disclosed |
| Human continuation | Evidence/authority needs judgment | Reviewer time and handoff delay |
| Automatic budget increase | Avoid; requires measured owner approval and clear cap | Unbounded cost/behavior expansion if implicit |

### Failure walkthrough

- **What you notice:** a run reaches the budget and returns a success-shaped partial answer.
- **What to check:** incomplete state/terminal marker or missing evidence references.
- **Possible cause:** no explicit exhausted outcome.
- **How to recover:** mark incomplete, suppress consequential effects, and route to fallback/review.
- **How to prevent a repeat:** terminal-state schema and tests for timeout, step exhaustion, denial, and unavailable tool. Owner-approved representative evidence can justify budget changes.

> **Common misconceptions**
>
> - A budget is not an optimization hint; it is a safety boundary.
> - Approval timeout means no effect unless the system can prove otherwise.
> - Fallback must disclose reduced capability and must not invent completion.

**Runnable lab:** the deterministic state machine stops at its configured step limit and requires approval for the simulated write branch.

<details><summary>Interview questions and model answers — budgets and approval</summary>

1. **What budgets may be needed?** Steps, time, tokens, retries, tool calls, concurrency, and side effects.
2. **What happens when a run exhausts its budget?** A distinct incomplete terminal state, no unapproved effect, and a safe fallback/owner path.
3. **What must be checked after approval?** Exact scope, approver, current state/permission, idempotency key, effect result, and audit evidence.

</details>

### Exercise 3: Define a bounded fallback

Specify user-visible behavior when a workflow exhausts its step or time budget while collecting invoice evidence. **Medium.** Hint: partial evidence is not a completed result. [Model answer](../../solutions/ch21/exercise-fallback.md).

## Mid-chapter Exercises

### Exercise 4: Choose workflow or agent

For a workflow that follows a fixed checklist except when one of several source documents is missing, choose a design and state what evidence could change it. **Medium.** [Model answer](../../solutions/ch21/exercise-choice.md).

## Chapter Project: Bounded workflow simulator

### Overview and learning goals

Implement a deterministic state machine that gathers synthetic invoice evidence, stops at a step budget, and gates a simulated consequential action behind explicit approval.

### Customer context

Use in-memory synthetic Ledgerly records and a deterministic stub response. There is no external MCP server, model, database, or customer effect.

### Functional requirements

1. Track run ID, state, step count, evidence IDs, tool outcomes, and terminal state.
2. Enforce a configured maximum step/tool-call budget and reject further work after exhaustion.
3. Validate tool arguments/results and keep authorized IDs scoped.
4. Separate proposal from simulated mutation; require exact approval and idempotency.
5. Return a safe deterministic fallback for budget exhaustion, missing evidence, or tool error.

### Non-functional requirements

Offline, deterministic, bounded, synthetic-only, no real model/provider/MCP use, and explicit audit/approval limits.

### Deliverables and exact file tree

```text
solutions/ch21/
  tool-boundary.md
  run-policy.json
  exercise-decompose.md
  exercise-server.md
  exercise-fallback.md
  exercise-choice.md
  workflow.py
  expected-output.txt
labs/ch21-agents/
  README.md
  workflow.py
  expected-output.txt
  check.py
  tests/test_workflow.py
```

### Step-by-step guide

1. Define allowed states, transitions, terminal outcomes, and synthetic tools.
2. Add strict argument/result validation and per-run call count.
3. Limit the number of steps. On exhaustion, return `incomplete` and send the case to a person. The lab counts steps; a wall-clock deadline is a separate extension.
4. Add proposal/approval/revalidation/idempotency as a separate path.
5. Test tool errors, denied approval, duplicate action, and budget exhaustion.

### Acceptance criteria

```bash
python labs/ch21-agents/workflow.py
python -m unittest discover -s labs/ch21-agents/tests -v
python labs/ch21-agents/check.py solutions/ch21
```

Expected output matches `expected-output.txt`. Tests prove no effect without approval, no repeated action, and a distinct exhausted state.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Open-ended agent default | Some workflow steps | Deterministic/variable split clear | Evidence for autonomy choice explicit |
| Scope/correctness | Unbounded loop | Basic cap | State, budget, and terminal cases | Failure/retry/idempotency tested |
| Data handling | Unscoped tool results | Some ID checks | Permission and citations validated | Stale/missing evidence abstains |
| Reliability/security | Writes without approval | Approval unclear | Exact approval and safe fallback | Audit and recovery owner complete |
| Communication/handover | Partial result looks complete | Generic error | Explicit state and owner action | Reviewer can reconstruct full run |

### Self-review checklist

- Empty/late/duplicate/partial tool result?
- Who handles exhausted/blocked runs at 3 a.m.?
- What if access is revoked mid-run?
- Can a duplicate write be rejected and an ambiguous write reconciled?
- Who approves step/cost limits, tool scopes, and MCP server use?

### Stretch goals

1. Add bounded retry with deterministic backoff and a per-tool cap.
2. Add a simulated MCP server identity/version and reject unapproved server changes.
3. Add a review queue state with explicit expiry and resume token.

### Reference solution

See `solutions/ch21/`.

## Recap

- Use a workflow for known paths and constrain any dynamic model decision.
- Track state, evidence, tool calls, and terminal outcome.
- Keep authorization in application code and review MCP servers as independent trust boundaries.
- Enforce step/time/cost limits and safe fallback.
- Bind human approval to exact effects and prevent duplicate actions.

## Self-check Quiz

1. When is a workflow preferable to an agent loop?
2. Does MCP compatibility establish that a server is trusted?
3. What should happen after step-budget exhaustion?
4. What does human approval bind to?
5. A tool write times out after a possible effect. How should retry proceed?

<details><summary>Show quiz answers</summary>

1. When steps and decisions are known or repeatability/error control matters.
2. No; server identity, ownership, permissions, data flow, schemas, and implementation must be reviewed.
3. Mark the run incomplete, suppress effects, and route to a disclosed safe fallback/reviewer.
4. Exact action, target/values, evidence/version, approver, and current-state validation.
5. Check durable action state and retry only under the same idempotency key and approved policy.

</details>

## Further reading

- [LLM and MCP source-claim discipline](../../SOURCES.md#ai--llm).
- [Deterministic local stub boundary](../../world/README.md#frozen-world-interface-v1).
