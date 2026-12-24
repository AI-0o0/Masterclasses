# Chapter 18: LLM Fundamentals for Builders

## Title and Overview

**Which part of an invoice review needs a language model?**

A large language model (LLM) can draft a plain-language explanation. Ordinary code can add the payments. Keeping those tasks separate makes the result easier to check.

- **Try this:** Write a version that works without the model. Compare what a draft adds and what new checks it needs.
- **What success looks like:** You can explain how much text the model processes, what could delay it and when to skip it.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Explain tokens, context windows, sampling, and why output can vary.
- Decide when deterministic code, search, rules, or an LLM best fits the task.
- Estimate token volume and cost from explicitly assumed parameters.
- Identify latency, rate-limit, privacy, and availability constraints to verify with current provider documentation.
- Design a fallback and user-visible uncertainty path without claiming model quality from a stub.

## Concept 1: Understand context, tokens, and non-determinism

### Mental model

A token is a piece of text, sometimes just part of a word. A model reads a limited amount of text at once and produces an answer one token at a time. Instructions, examples and retrieved passages all take space. Even the same question can produce different answers, so test the facts the answer needs to preserve.

**Diagram 18.1 — The prompt budget is shared by instructions, evidence, history, and output.**

```mermaid
flowchart LR
    I[Instructions] --> C[Bounded context]
    H[History] --> C
    R[Retrieved evidence] --> C
    T[Tool results] --> C
    C --> G[Generation configuration]
    G --> O[Variable output]
    O --> V[Validation and user decision]
```

#### Monday at the customer — fictional composite

Ledgerly wants a model to summarize invoice exceptions with citations.

- **Tempting wrong move:** paste the entire export and trust a fluent answer.
- **Better move:** Establish the minimal authorized context, include only relevant evidence, enforce output schema/citations, and expose uncertainty or abstention. A test showing that a deterministic SQL report fully satisfies the task could remove the model from the design; broader language variation may justify a bounded model-assisted summary.

### Tradeoffs

| Choice | Choose it when | Cost if wrong |
|---|---|---|
| Larger context | Evidence genuinely cannot be narrowed and provider supports it | More tokens, cost, latency, and irrelevant/conflicting content |
| Retrieval/selection | Only a subset is needed | Selection can omit required evidence and needs evaluation |
| Lower-variance decoding | Repeatability matters and provider behavior supports settings | Does not make output factual or fully deterministic |
| Deterministic code | Rules and data transformations are explicit | Brittle if the task depends on open-ended language interpretation |

### Failure walkthrough

- **What you notice:** an answer changes between runs or omits a cited record.
- **What to check:** replay differs, token/context budget is exceeded, or citation validation fails.
- **Possible cause:** variable generation, context truncation, or evidence selection.
- **How to recover:** mark the result unverified, preserve request/config/version and evidence IDs, then route to deterministic report or human review.
- **How to prevent a repeat:** bound context, log safe metadata, validate structure and citations, and evaluate representative cases. A current provider contract or improved retrieval evidence may change feasibility.

> **Common misconceptions**
>
> - A token is not a word or character; accounting depends on the model/provider tokenizer.
> - A repeatable prompt is not a guarantee of identical or correct output.
> - A citation-shaped string is not proof that cited evidence supports a claim.

**Runnable lab:** `labs/ch18-llm-fundamentals/` calculates token/cost scenarios from assumed inputs and checks fallback decisions; it makes no model call.

<details><summary>Interview questions and model answers — context and generation</summary>

1. **What uses context budget?** Instructions, user input, history, retrieved evidence, tool results, and generated output according to the model's accounting rules.
2. **Does temperature zero guarantee correctness?** No. Configuration may affect variability but does not establish source truth or remove all provider-side variation.
3. **What should happen when evidence is missing?** Return a bounded abstention/uncertainty or route to a human/deterministic workflow; do not fabricate support.

</details>

### Exercise 1: Reduce context safely

Complete [Exercise 1: Reduce context safely](../../exercises/ch18/context.md). [Model answer](../../solutions/ch18/exercise-context.md).

## Concept 2: Choose an LLM only where language capability is needed

### Mental model

**Think about this:** Would a sum calculated in code be easier to verify than a number generated in a reply?

Start from task requirements and error consequences. Deterministic parsing, SQL, search, and rules are usually easier to inspect for exact calculations and stable schemas. An LLM can help with classification, summarization, or language variation when evidence is available and errors are contained. Hybrid designs keep deterministic operations and permissions outside model authority, validate model output, and require human approval for consequential effects.

**Diagram 18.2 — Route each task to the least uncertain method that meets the need.**

```text
Task -> exact rule/calculation? -> deterministic code/query
    -> language ambiguity? -> bounded LLM over approved evidence -> validate -> human/reviewer
    -> consequential action? -> explicit approval gate, never model-only authority
```

#### Monday at the customer — fictional composite

Finance asks for invoice totals, exception reasons, and a readable daily summary.

- **Tempting wrong move:** send the entire workflow to a model.
- **Better move:** Compute totals and exception IDs with deterministic code, then optionally use a model to draft a constrained summary from those results. If the summary offers no measurable improvement over a template, remove the model component.

### Tradeoffs

| Method | Choose it when | Cost if wrong |
|---|---|---|
| SQL/rules | Exact conditions, joins, and arithmetic are defined | Hard-coded rules may not cover evolving language cases |
| Search/retrieval | User needs source documents or known records | Ranking can miss relevant evidence |
| LLM assistance | Language variation or synthesis is valuable and evaluable | Unsupported text, variable outputs, and operational/privacy cost |
| Human review | Error cost is high or policy is ambiguous | Slower throughput and reviewer workload |

### Failure walkthrough

- **What you notice:** fluent summaries disagree with deterministic totals.
- **What to check:** generated numbers lack matching source IDs/control outputs.
- **Possible cause:** model was assigned exact calculation or authority.
- **How to recover:** withdraw the summary, recompute via deterministic path, and show the discrepancy to the owner.
- **How to prevent a repeat:** separate calculation from narration and validate all claims against supplied evidence. If a task can be expressed as a stable rule, that evidence favors removing the model.

> **Common misconceptions**
>
> - “AI-powered” is not a requirement; a simpler method may meet the user's need better.
> - A model can produce a correct-looking result from incomplete evidence.
> - Human review does not repair a workflow that hides context or provides no traceability.

**Checkable artifact:** `solutions/ch18/decision-record.md` states the model/no-model boundary.

<details><summary>Interview questions and model answers — method selection</summary>

1. **When should you not use an LLM?** When exact deterministic methods meet the requirement, evidence cannot be safely supplied, or errors cannot be bounded/evaluated.
2. **What belongs outside a model?** Authentication, authorization, arithmetic/source-of-truth logic, irreversible effects, and approval decisions.
3. **How do you justify a model component?** Show a task need that deterministic alternatives do not meet, define measurable acceptance, and test safe failure/fallback paths.

</details>

### Exercise 2: Remove unnecessary model work

Complete [Exercise 2: Remove unnecessary model work](../../exercises/ch18/method.md). [Model answer](../../solutions/ch18/exercise-method.md).

## Concept 3: Budget latency, tokens, rate limits, and cost

### Mental model

**Think about this:** If a retry sends the entire prompt again, how much extra text gets processed?

Input/output tokens, request volume, retries, and model choice affect resource use. Measure representative inputs and calculate scenarios from explicit assumptions; provider prices and limits change, so verify current official documentation before procurement or production estimates. Account for retries, concurrency, fallback, caching, and human review. If a call exceeds the agreed time or quota, fail safely and preserve the deterministic path.

**Diagram 18.3 — A scenario estimate is inputs plus an explicit calculation and current verification.**

```mermaid
flowchart LR
    A[Assumed calls and tokens] --> C[Scenario calculator]
    P[Assumed price inputs] --> C
    C --> R[Estimated range/result]
    R --> V[Verify current provider limits/pricing]
    V --> G[Owner acceptance and budget gate]
    G --> F[Fallback on timeout/quota]
```

#### Monday at the customer — fictional composite

The pilot owner asks whether a summary feature fits the team's budget and response window.

- **Tempting wrong move:** quote a remembered vendor price.
- **Better move:** Record assumed call volume, input/output tokens, retry rate, and price inputs separately; label the estimate as scenario math and verify current terms directly with the provider and procurement owner. A measured representative workload and current contract can replace assumptions.

### Tradeoffs

| Control | Choose it when | Cost if wrong |
|---|---|---|
| Token/request budget | Usage must be bounded | Too-low budget can truncate evidence or block users |
| Timeout/deadline | User workflow has a response boundary | Too-short limit can abandon useful work; too-long ties resources |
| Rate-limit handling | Calls share provider quota | Retry storms worsen throttling |
| Cache | Repeated requests are safe and freshness policy permits | Stale or cross-user data can leak or mislead |
| Deterministic fallback | Model service is slow/unavailable | Fallback may have reduced capability that must be disclosed |

### Failure walkthrough

- **What you notice:** model use exceeds a scenario budget or users wait without a result.
- **What to check:** token/request counters, timeout and rate-limit errors, retry volume, fallback state.
- **Possible cause:** costs omitted retries/concurrency or no bounded path.
- **How to recover:** stop/reduce optional calls, serve deterministic output or clearly mark unavailable, and notify the owner.
- **How to prevent a repeat:** scenario calculator, per-user/project caps, bounded retries, and budget alerts. Current provider terms and observed workload can change estimates.

> **Common misconceptions**
>
> - A scenario cost is not a provider quote or a performance benchmark.
> - Average latency hides tail behavior and retry/fallback cost.
> - Cache hits are safe only when identity, permissions, freshness, and invalidation are correct.

**Runnable lab:** the assumed-input calculator is in `labs/ch18-llm-fundamentals/cost.py`; exact inputs and arithmetic are recorded under `calc/`.

<details><summary>Interview questions and model answers — operations and cost</summary>

1. **What inputs belong in an estimate?** Request volume, input/output token distributions, retries, fallback, assumed pricing, and workload/concurrency context.
2. **What do you do on a provider rate limit?** Follow current documented guidance within a bounded deadline, reduce optional work, and use a disclosed fallback or hold.
3. **How should cost claims be presented?** As dated/assumed scenario calculations until current provider terms and representative workload are verified.

</details>

### Exercise 3: Review an assumed-cost estimate

Complete [Exercise 3: Review an assumed-cost estimate](../../exercises/ch18/cost.md). [Model answer](../../solutions/ch18/exercise-cost.md).

## Mid-chapter Exercises

### Exercise 4: Define a fallback

Complete [Exercise 4: Define a fallback](../../exercises/ch18/fallback.md). [Model answer](../../solutions/ch18/exercise-fallback.md).

## Chapter Project: Model-use decision and scenario calculator

### Overview and learning goals

Create a decision record for an optional exception-summary model and compute a transparent assumed-input scenario.

### Customer context

Fictional Ledgerly has deterministic reconciliation output and wants readable exception summaries. No provider, pricing, limits, or production data access is selected. Use synthetic inputs only; make no model call.

### Functional requirements

1. Compare deterministic and LLM-assisted options; identify an explicit no-model condition.
2. Compute input/output token totals and cost from named assumed parameters.
3. Include rate-limit/timeout behavior, deterministic fallback, and user-visible uncertainty.
4. Separate assumed inputs from current provider facts and name who must verify/approve.
5. Keep arithmetic reproducible and output deterministic.

### Non-functional requirements

Offline, standard library, no provider credentials, no real prices/claims, bounded calculator inputs, and explicit sample limitations.

### Deliverables and exact file tree

```text
solutions/ch18/
  decision-record.md
  cost-scenario.json
  exercise-context.md
  exercise-method.md
  exercise-cost.md
  exercise-fallback.md
  cost.py
  expected-output.txt
labs/ch18-llm-fundamentals/
  README.md
  cost.py
  scenario.json
  expected-output.txt
  check.py
  tests/test_cost.py
```

### Step-by-step guide

1. State task, users, evidence, error costs, and deterministic baseline.
2. Set explicit assumed volume/token/price inputs; do not attribute them to a provider.
3. Calculate input/output totals and scenario cost, including retries or a stated exclusion.
4. Define budget, timeout, rate-limit, fallback, and uncertainty behavior.
5. Run tests and label the result as scenario math, not a quote or model-quality result.

### Acceptance criteria

```bash
python labs/ch18-llm-fundamentals/cost.py
python -m unittest discover -s labs/ch18-llm-fundamentals/tests -v
python labs/ch18-llm-fundamentals/check.py solutions/ch18
```

Output matches `expected-output.txt`; tests cover arithmetic, invalid inputs, and output determinism. The math checker recomputes the declared assumed-input calculation.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Adds model by default | Names alternatives | Ties model to a language need | States evidence for removing it |
| Scope/correctness | Unsupported claims | Some assumptions | Reproducible token/cost scenario | Retries/fallback and uncertainty accounted for |
| Data handling | Sends broad/unapproved context | Some minimization | Approved evidence only | Access and cache boundaries explicit |
| Reliability/security | No fallback | Generic timeout | Bounded failure and disclosure | Owner-run budget/incident path |
| Communication/handover | Calls estimate a quote | Caveat vague | Assumptions and approver named | Current verification and change review defined |

### Self-review checklist

- Empty/late/duplicate/partial evidence?
- Who responds at 3 a.m. to a budget or provider outage?
- What if access is lost during evidence retrieval?
- Can a feature flag disable model use and preserve deterministic work?
- Who approves prompt data, provider terms, budget, and fallback language?

### Stretch goals

1. Add an assumed retry-rate sensitivity analysis as separate calculation records.
2. Add deterministic token-count fixtures from the course stub boundary without claiming tokenizer equivalence.
3. Add a feature-flag simulation and prove fallback output remains explicit.

### Reference solution

See `solutions/ch18/`.

## Recap

- Treat model output as variable and validate evidence, schema, and citations.
- Use deterministic code for exact calculations and stable business rules.
- Minimize context and keep authority, permissions, and approvals outside the model.
- Calculate from explicit assumptions; verify current provider terms before real estimates.
- Bound time/quota and disclose deterministic fallback or uncertainty.

## Self-check Quiz

1. What contributes to a model's input context?
2. Does a lower-variance generation setting prove a claim is correct?
3. Which method should compute invoice totals?
4. What must be included in a cost estimate besides successful-call count?
5. What should a timeout fallback communicate?

<details><summary>Show quiz answers</summary>

1. Instructions, user input, history, retrieved evidence, and tool results under the model's token accounting.
2. No; correctness still needs evidence and validation.
3. Deterministic arithmetic over validated source records.
4. Input/output tokens, retries, request volume, assumed price, concurrency/fallback, and workload context.
5. That the model result is unavailable, what deterministic information remains, and how to retry/escalate under policy.

</details>

## Further reading

- [LLM source and claim discipline](../../SOURCES.md#ai--llm).
- [Deterministic local LLM boundary](../../world/README.md#frozen-world-interface-v1).
