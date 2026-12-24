# Chapter 22: Evaluating LLM Systems

## Title and Overview

**How do you know whether a change made the assistant better?**

Evaluation means testing the system against examples with known expectations. A useful test tells you whether a failure came from the search, the answer or the final action.

- **Try this:** Take a question a reviewer can check. Write down what evidence should be found and what a good answer must say.
- **What success looks like:** You can explain what a passing test shows and what it leaves uncertain.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Build versioned golden cases with explicit labels and provenance.
- Separate retrieval, task, and generation measures.
- Select metrics that match the user-visible failure cost.
- Use regression gates without treating a small sample as a population guarantee.
- Review model-judge limits and involve domain experts.
- Separate offline evaluation from monitored online evidence.

## Concept 1: Golden cases and labels

### Mental model

A golden set is a collection of examples with answers a reviewer has checked. For each example, save the question, the evidence and what a correct answer must include. Record who checked it and which version they used. When reviewers disagree, keep their reasons visible.

**Diagram 22.1 — Labels are reviewed evidence with lineage.**

```mermaid
flowchart LR
 I[Representative input] --> R[Expert rubric and label]
 R --> G[Versioned golden case]
 G --> E[Evaluation run]
 E --> X[Failure review and relabel decision]
 X --> G
```

#### Monday at the customer — fictional composite

Ledgerly has a short set of invoice questions. A tempting shortcut is to ask one engineer to label them from memory. Instead, have a domain owner review source evidence and record rubric, disagreements, and case origin. Expand the set when production-like failure reports reveal missing categories.

| Option | Choose when | Cost if wrong |
|---|---|---|
| Expert labels | Domain correctness matters | Review time |
| Heuristic labels | Properties are mechanically checkable | Hidden semantic errors |
| Consensus labels | Disagreement is material | Slower curation |

**Failure walkthrough:** inconsistent labels show up as unstable scores; inspect rubric and source provenance, adjudicate with the owner, and version the changed labels. The local golden file is `labs/ch22-evaluation/golden.json`.

> **Common misconceptions**
>
> - A golden label is not self-validating.
> - A larger set can still be biased or mislabeled.

<details><summary>Interview questions and answers</summary>

1. What belongs in a case? Input, expected properties, source, rubric/version, and owner.
2. What do you do with disagreement? Record it and get domain adjudication.
3. Why version labels? So score changes can be traced to system or label changes.

</details>

### Exercise 1: Review a golden case

Review an ambiguous invoice answer and specify its evidence, rubric, and label owner. Include one unresolved ambiguity. **What a good answer contains:** traceable source, explicit criterion, and disposition. **Hint:** keep facts separate from interpretation. **Difficulty:** Medium. [Answer](../../solutions/ch22/exercise-golden.md).

## Concept 2: Retrieval, task, and generation metrics

### Mental model

**Think about this:** Did search find the right guide? Did the answer accurately explain it? Score those separately.

Check three things separately. Did search find the right passage? Did the requested task succeed? Does the answer match the passage and include what matters? One combined score can hide which step failed.

**Diagram 22.2 — Evaluate the stages independently.**

```text
Query -> retrieval evidence -> answer -> task outcome
          retrieval metrics    generation checks
```

#### Monday at the customer — fictional composite

A correct answer appears despite missing the authoritative policy because the fixture contains a coincidentally matching phrase. Separate source-recall checks from answer correctness and inspect citations. Change the recommendation if reviewed cases show the chosen metric fails to flag user-impacting errors.

| Measure | Choose when | Cost if wrong |
|---|---|---|
| Useful passages in the first few results | Missing the right source is costly | Extra passages can take more review |
| Relevant passages among the first few results | Review time is limited | A useful passage may appear too low down |
| Exact result check | The program must return an exact value | A harmless wording change can fail the check |
| Human review against a checklist | The meaning of an answer matters | Review takes time and people may disagree |

**Failure walkthrough:** task score stays high while citations degrade; split stage metrics, inspect examples, and fix retrieval or generation separately. The local harness checks the stub response and compares two saved source labels. It does not run a search. For a live lookup against the local corpus, try [Chapter 32](../part5-delivery-capstone/32-support-rag.md).

> **Common misconceptions**
>
> - Exact text match is not a general quality metric.
> - Retrieval success does not establish answer correctness.

<details><summary>Interview questions and answers</summary>

1. Why separate retrieval and generation? To locate which stage causes failure.
2. When is exact match useful? For structured deterministic outputs with a strict contract.
3. What is a citation check? A check that cited evidence exists and supports the claim under a defined rubric.

</details>

### Exercise 2: Choose measures

For a policy assistant, choose one retrieval measure and two answer checks. **What a good answer contains:** definitions, failure costs, and review examples. **Hint:** distinguish evidence presence from answer support. **Difficulty:** Hard. [Answer](../../solutions/ch22/exercise-metrics.md).

## Concept 3: Regression gates, judges, and sample limits

### Mental model

**Think about this:** If all three examples pass, what kinds of customer questions have you still never tested?

Run the same saved examples after each change. Agree which failure should stop a release. A small or one-sided set cannot prove that the system works for every user. An AI judge can help sort answers, but compare its decisions with a person’s review before relying on it.

**Diagram 22.3 — A gate is evidence for release review.**

```mermaid
flowchart TD
 V[Versioned candidate] --> O[Offline suite]
 O --> G{Gate conditions pass?}
 G -->|No| H[Investigate and hold]
 G -->|Yes| P[Limited pilot and monitoring]
 P --> F[Feedback and expert review]
```

#### Monday at the customer — fictional composite

A small evaluation suite passes, and a team proposes declaring the assistant reliable. Treat the result as regression evidence only, disclose sample composition, and run a controlled pilot with feedback and expert review. Broader coverage or repeated failures can change release criteria.

| Approach | Choose when | Cost if wrong |
|---|---|---|
| Hard regression gate | Known critical cases | False block from brittle labels |
| Judge-assisted triage | High review volume | Judge bias or correlated errors |
| Expert review | High consequence or ambiguity | Limited throughput |

Tradeoffs include reviewer capacity, false blocks from brittle labels, and judge bias. Choose measures that expose the user-impacting failure under review.

**Failure walkthrough:** a gate passes while new failure types emerge; compare case coverage with feedback, add reviewed cases, and hold risky behavior behind a feature flag. The harness is `labs/ch22-evaluation/evaluator.py`.

> **Common misconceptions**
>
> - Offline passing is not online validation.
> - A judge score is not ground truth.
> - Small samples provide weak evidence about rare failures.

<details><summary>Interview questions and answers</summary>

1. What can an offline gate establish? Regression behavior on its reviewed cases.
2. How should a judge be used? As a measured aid validated against expert labels.
3. What complements offline tests? A bounded pilot, monitoring, feedback, and expert review.

</details>

### Exercise 3: Set a release gate

Define a gate for a high-impact answer change, including a failure that requires hold. **What a good answer contains:** critical cases, owners, and escalation. **Hint:** do not hide severe failures in an average. **Difficulty:** Hard. [Answer](../../solutions/ch22/exercise-gate.md).

## Mid-chapter Exercises

Exercises 1–3 appear after their related concepts.

## Chapter Project: Golden-case evaluation harness

### Overview and learning goals

Extend the deterministic harness to track labeled cases, stage metrics, and a visible regression decision.

### Customer context

Fictional Ledgerly needs repeatable checks for invoice questions. Data is synthetic; no provider or customer system is contacted.

### Functional requirements

1. Load the fixed cases in `golden.json`. Check unique IDs and compare the expected reply and source labels. Record any changes to the cases in version control.
2. Report retrieval and task measures separately.
3. Fail the gate when required cases fail; show case-level results.
4. Document expert review and label changes.

### Non-functional requirements

Use deterministic offline execution, preserve inputs, and make the stub boundary explicit. Numeric acceptance thresholds are scenario choices owned by the learner; no benchmark is implied.

### Deliverables and exact file tree

```text
labs/ch22-evaluation/evaluator.py
labs/ch22-evaluation/golden.json
labs/ch22-evaluation/expected-output.txt
labs/ch22-evaluation/tests/test_evaluator.py
solutions/ch22/evaluation-policy.md
solutions/ch22/exercise-golden.md
solutions/ch22/exercise-metrics.md
solutions/ch22/exercise-gate.md
```

The evaluator exposes `evaluate(cases_path=CASES)`. Golden cases contain synthetic prompts and labels; no secrets or customer data are allowed.

### Step-by-step guide

1. Define the case schema and label owner.
2. Add stage-specific checks and case-level results.
3. Define a gate that reports failures clearly.
4. Add regression tests and review label provenance.

### Acceptance criteria

```bash
python labs/ch22-evaluation/evaluator.py
python -m unittest discover -s labs/ch22-evaluation/tests -v
```

Expected output must match `expected-output.txt`; tests must include a failing-label case.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Understanding | No labels | Basic cases | Reviewed provenance | Coverage gaps explicit |
| Scope | One aggregate | Some stage checks | Separate measures | Failure costs drive gates |
| Correctness | No tests | Happy path | Negative regression test | Ambiguity/version changes tested |
| Data | Untraceable | IDs only | Source and rubric | Owner review recorded |
| Reliability | Silent pass | Basic gate | Visible failure | Safe hold and recovery |
| Security | Real sensitive data | Unclear handling | Synthetic only | Access and retention considered |
| Communication | Score only | Some detail | Case failures visible | Owner action clear |
| Handover | No policy | Informal | Repeatable commands | Label stewardship assigned |

### Self-review checklist

- What happens for empty or late evaluation data?
- Who reviews failures at 3 a.m.?
- Who approves label and gate changes?
- What if access to source evidence is revoked?
- Can a release be rolled back?
- Who owns the case set after handover?

### Stretch goals

1. Add per-category slices.
2. Compare judge scores with expert labels.
3. Add a simulated online feedback import with privacy checks.

### Reference solution

See the matching `labs/ch22-evaluation/` files and `solutions/ch22/` artifacts.

## Recap

- Version cases, labels, and rubrics.
- Track retrieval, task, and generation separately.
- Use gates to catch defined regressions.
- Treat judges as aids requiring validation.
- State sample limitations and review failures with experts.
- Pair offline evaluation with monitored pilot evidence.

## Self-check Quiz

1. What provenance should a golden case keep?
2. Why separate retrieval and generation measures?
3. What does an offline regression gate establish?
4. How should model judges be validated?
5. A small suite passes but a severe new failure is reported. What next?

<details><summary>Quiz answers</summary>

1. Source, rubric/version, label owner, and case identity.
2. To diagnose stage-specific failures.
3. Behavior on the tested cases and conditions.
4. Compare with expert-reviewed labels and inspect disagreements.
5. Hold affected behavior, investigate, add reviewed coverage, and escalate to the owner.

</details>

## Further reading

- [AI / LLM source discipline](../../SOURCES.md#ai--llm).
- [Shared deterministic stub](../../world/llm_client.py).
