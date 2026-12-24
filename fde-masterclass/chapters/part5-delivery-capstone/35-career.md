# Chapter 35: Career and Interview Playbook

## Title and Overview

**How do you show an interviewer what you actually contributed?**

A list of tools tells the panel very little about your decisions. A small example that someone else can run gives them something specific to ask about.

- **Try this:** Pick a project, show one failure and explain your part in fixing it. Then let a peer change one of the constraints.
- **What success looks like:** You can tell a truthful project story, defend a design and implement a small payment reader.

**Fictional customer:** Orchard Dispatch asks, “Show that you can own an integration.”

## Learning Objectives

After this chapter you can:

- Show your personal contribution to a project.
- Design around the time data becomes available.
- Read every page safely.
- Explain a simulated failure honestly.
- Reproduce the `cap` outcome and explain its consequences.

### Mock panel procedure

Choose a prompt from each group below. Answer before expanding the evidence cue. A peer should mark each answer **unsupported**, **specific**, or **reproducible**. Advance a story to the portfolio only when the peer can name your decision, reproduce its evidence and state the remaining uncertainty. Repeat the weakest category with a new constraint. Compare your draft with the [worked portfolio and interview response](../../solutions/ch35/portfolio.md).

### Coding contract

The sample API uses cursors—page markers that tell you where to continue. Start at `start`. Each page has `rows` and `next`. A row contains a nonblank text ID and a whole-number value. A `null` next cursor means there are no more pages. Count each ID once, and report a complete result only after reading every page. Stop if a page is missing or malformed, a cursor repeats, values conflict or the page limit is reached. This function does not sign in or save progress; explain where a real client would do those jobs.

## Practice bank: 30 prompts

### Portfolio and role fit

1. Choose a project where you changed the requested solution.

<details><summary>Evidence to listen for</summary>

Show the original request, observed work and revised acceptance criterion.

</details>

2. Explain which part of a team delivery was yours.

<details><summary>Evidence to listen for</summary>

Distinguish your implementation, a teammate’s review and the customer’s decision.

</details>

3. Replace a confidential screenshot with public evidence.

<details><summary>Evidence to listen for</summary>

Rebuild the failure on synthetic data and disclose what cannot be demonstrated.

</details>

4. Show why an internal script deserves a portfolio entry.

<details><summary>Evidence to listen for</summary>

Demonstrate a repeatable operational decision and a handover test.

</details>

5. Compare an FDE role with a platform engineering role.

<details><summary>Evidence to listen for</summary>

Describe the balance between customer ownership and reusable infrastructure you want.

</details>

### Case decomposition

6. A depot requests real-time reporting before shift close. What do you ask?

<details><summary>Evidence to listen for</summary>

Identify decision deadline, data arrival pattern and cost of delay.

</details>

7. The sponsor wants AI while users need missing payment dates. Where do you begin?

<details><summary>Evidence to listen for</summary>

Observe the workflow and demonstrate a deterministic missing-data report.

</details>

8. An export has no documented owner. Can the pilot proceed?

<details><summary>Evidence to listen for</summary>

Separate local exploration from authorized ingestion and escalate ownership.

</details>

9. Two teams disagree on delivered shipment counts. Structure discovery.

<details><summary>Evidence to listen for</summary>

Reconcile grain, time boundary, exclusions and repeated events on a shared example.

</details>

10. Your change window shrinks. Which slice survives?

<details><summary>Evidence to listen for</summary>

Preserve a read-only path, its acceptance check and time to restore.

</details>

### API integration coding

11. Read a paginated endpoint with an empty intermediate page.

<details><summary>Evidence to listen for</summary>

Follow the documented cursor until its terminal value with a bounded loop.

</details>

12. Handle an API returning the same cursor indefinitely.

<details><summary>Evidence to listen for</summary>

Track visited cursors and surface an incomplete result without publishing partial data.

</details>

13. Merge pages where one ID repeats with different values.

<details><summary>Evidence to listen for</summary>

Reject the conflict and preserve minimal evidence for the source owner.

</details>

14. Adapt a client to a renamed amount field.

<details><summary>Evidence to listen for</summary>

Use an explicit version adapter and validate units before accepting either schema.

</details>

15. Recover from a lost response after a write.

<details><summary>Evidence to listen for</summary>

Query the durable action identity before an authorized idempotent retry.

</details>

### Integration system design

16. Connect a sealed network to an approved reporting workflow.

<details><summary>Evidence to listen for</summary>

Draw transfer approval, local validation, offline dependencies and recovery.

</details>

17. Design access-aware search after role revocation.

<details><summary>Evidence to listen for</summary>

Re-evaluate permissions before returning text and invalidate stale cached results.

</details>

18. Import a partial file drop without skipping late rows.

<details><summary>Evidence to listen for</summary>

Require a completion signal and atomically commit the checkpoint after validation.

</details>

19. Connect legacy payments to a canonical invoice model.

<details><summary>Evidence to listen for</summary>

Preserve source lineage, per-currency amounts and one-to-many relationships.

</details>

20. Monitor a pipeline that fails silently.

<details><summary>Evidence to listen for</summary>

Separate heartbeat, source freshness and successful processing signals.

</details>

### Project deep dive

21. Defend the Northwind crosswalk assumption.

<details><summary>Evidence to listen for</summary>

Explain who supplies currency, which rows are excluded and how a dispute blocks release.

</details>

22. Reconstruct a missed defect from your tests.

<details><summary>Evidence to listen for</summary>

Show the original blind spot, new fixture and observed failure before the fix.

</details>

23. Describe a design you rejected after a pilot.

<details><summary>Evidence to listen for</summary>

Identify the evidence that changed the decision and its limitations.

</details>

24. Explain why a passing evaluation still needed expert review.

<details><summary>Evidence to listen for</summary>

Distinguish fixture mechanics from real-world quality and identify uncovered cases.

</details>

25. Demonstrate a rollback you would trust.

<details><summary>Evidence to listen for</summary>

Compare restored business records and show how duplicate actions are prevented.

</details>

### Behavioral and growth

26. A champion pressures you to bypass a reviewer. Respond.

<details><summary>Evidence to listen for</summary>

Acknowledge the deadline and offer an approved demonstration with no writes.

</details>

27. Explain an incident to a sponsor while root cause is unknown.

<details><summary>Evidence to listen for</summary>

State observed impact, containment, uncertainty and the next update owner.

</details>

28. Describe a time you disagreed with a user.

<details><summary>Evidence to listen for</summary>

Show what you observed together and what would have changed your view.

</details>

29. Hand a fragile integration to an unfamiliar deputy.

<details><summary>Evidence to listen for</summary>

Use reverse shadowing and verify a recovery under the deputy’s own access.

</details>

30. Choose between deeper individual contribution and team leadership.

<details><summary>Evidence to listen for</summary>

Name a skill gap, an experiment and feedback that would change your choice.

</details>

### Portfolio, levels and career paths

Organize an entry around a decision. Include a synthetic reproduction, rejected alternative, test transcript and limitation. Use level descriptions as practice lenses: a junior can deliver a bounded change with support; a mid-level engineer can negotiate ownership, diagnose failure and hand it over. Organizations define levels differently.

**Figure 35.1 — Portfolio, levels and career paths: decision path**

```text
problem -> contribution -> artifact -> result -> limits
```

#### Monday at the customer — fictional composite

A portfolio lists technologies without showing what the candidate did.

- **Tempting wrong move:** add more product names.
- **What to check first:** Give a peer the project instructions and see whether they can reproduce one result.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** unverifiable impact.
- **What to do now:** Replace a tool list with a reproducible failure and explain your role.
- **When to reconsider:** a reviewer can independently reproduce your claim.

<details><summary>Common misconceptions and interview practice: How do you discuss confidential work?</summary>

Rebuild the example with invented records. Explain which steps you personally wrote and which parts of the original setting you left out.

[Compare your decision with the worked example](../../solutions/ch35/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Portfolio, levels and career paths](../../exercises/ch35/1.md) · [Model answer](../../solutions/ch35/exercise-1.md)
2. [Case decomposition and system design](../../exercises/ch35/2.md) · [Model answer](../../solutions/ch35/exercise-2.md)
3. [API integration coding](../../exercises/ch35/3.md) · [Model answer](../../solutions/ch35/exercise-3.md)
4. [Deep dives and behavioral stories](../../exercises/ch35/4.md) · [Model answer](../../solutions/ch35/exercise-4.md)

### Case decomposition and system design

Ask who acts on the result, which source wins a conflict, what latency changes the decision and who can approve access. Draw sources, identity boundary, checkpoint, failure path and customer owner. Compare a file-based slice with a live service.

**Figure 35.2 — Case decomposition and system design: decision path**

```text
operator decision -> constraints -> slice -> recovery -> acceptance
```

#### Monday at the customer — fictional composite

A dispatcher asks for live data but the upstream export closes only at shift end.

- **Tempting wrong move:** design a streaming system before tracing availability.
- **What to check first:** Compare when a dispatcher needs to act with when the source first publishes a usable record.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** an expensive design with unchanged freshness.
- **What to do now:** Offer a validated close report and explicitly label data age.
- **When to reconsider:** the upstream owner exposes an authorized earlier signal.

<details><summary>Common misconceptions and interview practice: Which questions should precede the architecture?</summary>

Ask what the dispatcher decides, how old the data may be and when the source updates. Faster polling cannot make an unpublished record appear.

[Compare your decision with the worked example](../../solutions/ch35/exercise-2.md).

</details>

### API integration coding

Say what the API returns before writing the loop. A `null` next cursor ends the read. An empty page may still point to another page. Keep records by stable ID, ignore identical repeats, reject conflicting values and publish only after the final page. For a very large import, discuss storing seen IDs on disk instead of keeping them all in memory.

**Figure 35.3 — API integration coding: decision path**

```text
first page -> validate -> deduplicate -> follow cursor -> publish
```

#### Monday at the customer — fictional composite

A server repeats a cursor after delivering a valid row.

- **Tempting wrong move:** return a plausible partial count.
- **What to check first:** Write down each page pointer in order and mark the first one you see twice.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** silent omissions.
- **What to do now:** Stop at the repeated cursor and keep the old snapshot.
- **When to reconsider:** a bounded replay reaches a valid terminal page.

<details><summary>Common misconceptions and interview practice: How do you test the pagination loop?</summary>

Try a final page, an empty page with a next pointer, a loop, conflicting values for one ID and an unavailable page. Only a complete read earns a count.

[Compare your decision with the worked example](../../solutions/ch35/exercise-3.md).

</details>

### Deep dives and behavioral stories

Organize a project story around four points: the situation, your task, what you did and what happened. Say who disagreed, what you personally changed and how you checked the result. Start with the effect on the work, then explain the code. End with a limit or a decision you would make differently now.

**Figure 35.4 — Deep dives and behavioral stories: decision path**

```text
situation -> ownership -> decision -> evidence -> reflection
```

#### Monday at the customer — fictional composite

A candidate describes a simulated recovery as a customer deployment.

- **Tempting wrong move:** substitute an invented production metric.
- **What to check first:** Ask which part of the claimed recovery a reviewer can run on a laptop.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** loss of trust.
- **What to do now:** Name the simulation and show the actual restart test.
- **When to reconsider:** an authorized deployment record supports a broader claim.

<details><summary>Common misconceptions and interview practice: What makes a failure story persuasive?</summary>

Explain what you assumed, show the test that exposed the mistake and name who checked the fix. Say explicitly when it was a simulation.

[Compare your decision with the worked example](../../solutions/ch35/exercise-4.md).

</details>

## Chapter Project

### Overview, customer context and learning goals

**Your task:** Demonstrate judgment from discovery through operational handover.

**Work through one case first.** In `empty-middle`, the middle page has no rows but points to another page. Follow it. The last page repeats `a` and adds `b`. Only the final null pointer lets you report `complete=2`.

### Functional requirements

1. Implement `decide(pages, limit=5)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the interview panel. What should a caller see if a page points back to itself? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied sample pages. The exercise makes no network calls and has no retry loop. It tests a local pagination function, not an authenticated API client. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch35-career/README.md           setup and starter command
labs/ch35-career/starter.py          learner implementation
labs/ch35-career/cases.json          scenario inputs and acceptance labels
labs/ch35-career/expected-output.txt exact reference transcript
labs/ch35-career/tests/test_ch35.py contract, replay and transcript checks
solutions/ch35/reference.py        executable reference
solutions/ch35/decision.md         owner handoff
solutions/ch35/exercise-1.md     worked exercise 1
solutions/ch35/exercise-2.md     worked exercise 2
solutions/ch35/exercise-3.md     worked exercise 3
solutions/ch35/exercise-4.md     worked exercise 4
```

### Step-by-step guide

1. Walk through `empty-middle`. List the inputs and the rule that determines the answer.
2. Predict `cap` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch35-career/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=35 python -m unittest discover -s labs/ch35-career/tests -v
```

Then compare with the reference:

```bash
python solutions/ch35/reference.py
python -m unittest discover -s labs/ch35-career/tests -v
```

All tests should pass. The reference prints these lines:

```text
empty-middle: complete=2
cycle: cursor-cycle
drift: invalid-page
conflict: conflict
broken: unavailable
cap: budget-exhausted
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

What should a caller see if a page points back to itself? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the interview panel.

### Reference solution

[Implementation](../../solutions/ch35/reference.py) · [Handoff](../../solutions/ch35/decision.md)

## Recap

- Replace a tool list with a reproducible failure and explain your role.
- Offer a validated close report and explicitly label data age.
- Stop at the repeated cursor and keep the old snapshot.
- Name the simulation and show the actual restart test.
- Retain the reviewed case and version.
- Rehearse recovery with the interview panel.

## Self-check Quiz

1. How do you discuss confidential work?
2. Which questions should precede the architecture?
3. How do you test the pagination loop?
4. What if `cap` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. Rebuild the example with invented records. Explain which steps you personally wrote and which parts of the original setting you left out.
2. Ask what the dispatcher decides, how old the data may be and when the source updates. Faster polling cannot make an unpublished record appear.
3. Try a final page, an empty page with a next pointer, a loop, conflicting values for one ID and an unavailable page. Only a complete read earns a count.
4. Expect `budget-exhausted`. Reproduce with the matching case before changing policy.
5. The interview panel, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
