# Chapter 27: Pilot to Production and Adoption

## Title and Overview

**If people signed in, did they actually use the tool?**

A dispatcher logs in, tries the new screen and finishes the job on paper. Counting sign-ins would hide the extra work.

- **Try this:** Watch one job from start to finish and ask where the dispatcher had to switch tools.
- **What success looks like:** You can distinguish missing access, an awkward workflow and days with no eligible work.

**Fictional customer:** Beacon Dispatch asks, “Enable the whole depot.”

## Learning Objectives

After this chapter you can:

- Count jobs that stayed on paper.
- Measure completed work separately from service health.
- Tell a quiet shift from one where nobody tried the tool.
- Reproduce the `abandoned` outcome and explain its consequences.

### Pilot design and entry criteria

Choose roles, shifts and difficult cases before inviting volunteers. Record how the current manual process handles each. In a *shadow test*, show the new tool’s suggestion while the existing dispatch process stays in charge. Compare the two before allowing the new tool to affect a delivery.

**Figure 27.1 — Pilot design and entry criteria: decision path**

```text
baseline -> shadow shift -> compare exceptions -> review
```

#### Monday at the customer — fictional composite

The dispatcher who helped design the tool runs every demo. The rest of the team watches.

- **Tempting wrong move:** score the demonstration as adoption.
- **What to check first:** Compare the dispatch list with the jobs recorded in the pilot.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** a rollout dependent on the champion.
- **What to do now:** Have an unfamiliar dispatcher complete an eligible job unaided.
- **When to reconsider:** representative shifts reproduce the result.

<details><summary>Common misconceptions and interview practice: What belongs in the total number of jobs used to measure adoption?</summary>

Count all jobs that could have used the tool, including those done on paper. Otherwise you lose sight of people who never tried it.

[Compare your decision with the worked example](../../solutions/ch27/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Pilot design and entry criteria](../../exercises/ch27/1.md) · [Model answer](../../solutions/ch27/exercise-1.md)
2. [Rollout waves, service targets and support](../../exercises/ch27/2.md) · [Model answer](../../solutions/ch27/exercise-2.md)
3. [Training and no-adoption response](../../exercises/ch27/3.md) · [Model answer](../../solutions/ch27/exercise-3.md)

### Rollout waves, service targets and support

Agree what “working well” means before each rollout wave. A *service level objective (SLO)* is a target the team measures, such as the share of requests that finish within a set time. A *service level agreement (SLA)* is a formal commitment; have the authorized people review its terms. Write down support hours, who to call and how to pause a rollout.

**Figure 27.2 — Rollout waves, service targets and support: decision path**

```text
cohort flag -> service check -> widen or restore
```

#### Monday at the customer — fictional composite

The day shift succeeds but night support has no escalation route.

- **Tempting wrong move:** promise continuous support based on the pilot.
- **What to check first:** Ask the night dispatcher to walk through a failed job and find the person on duty.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** unowned incidents.
- **What to do now:** Keep night dispatch manual and rehearse the escalation with the receiving team.
- **When to reconsider:** support accepts coverage and rollback works.

<details><summary>Common misconceptions and interview practice: How do you separate service health from adoption?</summary>

Count successful requests out of all eligible requests. Separately count jobs completed in the tool out of all eligible jobs. One job can generate several requests.

[Compare your decision with the worked example](../../solutions/ch27/exercise-2.md).

</details>

### Training and no-adoption response

Count how many jobs could use the tool, how many people could access it, how many tried it and how many finished. Ask an operator to show you a job they skipped. Train people on the decision they make during the job. Ask the owner before removing any required step.

**Figure 27.3 — Training and no-adoption response: decision path**

```text
eligible -> accessible -> attempted -> completed -> repeated
```

#### Monday at the customer — fictional composite

Users log in but retype jobs into a required register.

- **Tempting wrong move:** send another generic training email.
- **What to check first:** Watch where the operator leaves the new screen and what they type next.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** extra work disguised as engagement.
- **What to do now:** Observe duplicate entry and ask the register owner about an approved integration.
- **When to reconsider:** a follow-up shift completes the workflow without duplicate work.

<details><summary>Common misconceptions and interview practice: How should no eligible jobs be reported?</summary>

Report “no eligible jobs” when the shift had none. Eight eligible jobs with no attempts is a different result: investigate access and workflow.

[Compare your decision with the worked example](../../solutions/ch27/exercise-3.md).

</details>

## Chapter Project

### Overview, customer context and learning goals

**Your task:** Determine whether dispatchers can complete real work safely.

**Work through one case first.** In `empty`, nobody had a job that qualified. In `manual`, eight jobs qualified and nobody tried the tool. Ask the dispatcher to show how one of the eight was handled before you recommend more training.

### Functional requirements

1. Implement `decide(eligible, attempted, completed, support=True, rollback=True)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the operations sponsor. Can you tell from the counts alone whether a dispatcher lacked access? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied counts. The exercise makes no network calls and does not collect real adoption data. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch27-pilot/README.md           setup and starter command
labs/ch27-pilot/starter.py          learner implementation
labs/ch27-pilot/cases.json          scenario inputs and acceptance labels
labs/ch27-pilot/expected-output.txt exact reference transcript
labs/ch27-pilot/tests/test_ch27.py contract, replay and transcript checks
solutions/ch27/reference.py        executable reference
solutions/ch27/decision.md         owner handoff
solutions/ch27/exercise-1.md     worked exercise 1
solutions/ch27/exercise-2.md     worked exercise 2
solutions/ch27/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `empty`. List the inputs and the rule that determines the answer.
2. Predict `abandoned` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch27-pilot/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=27 python -m unittest discover -s labs/ch27-pilot/tests -v
```

Then compare with the reference:

```bash
python solutions/ch27/reference.py
python -m unittest discover -s labs/ch27-pilot/tests -v
```

All tests should pass. The reference prints these lines:

```text
empty: no-evidence
manual: observe-access
night: pause
shadow: wave-review
abandoned: review-friction
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

Can you tell from the counts alone whether a dispatcher lacked access? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the operations sponsor.

### Reference solution

[Implementation](../../solutions/ch27/reference.py) · [Handoff](../../solutions/ch27/decision.md)

## Recap

- Have an unfamiliar dispatcher complete an eligible job unaided.
- Keep night dispatch manual and rehearse the escalation with the receiving team.
- Observe duplicate entry and ask the register owner about an approved integration.
- Retain the reviewed case and version.
- Rehearse recovery with the operations sponsor.

## Self-check Quiz

1. What belongs in the total number of jobs used to measure adoption?
2. How do you separate service health from adoption?
3. How should no eligible jobs be reported?
4. What if `abandoned` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. Count all jobs that could have used the tool, including those done on paper. Otherwise you lose sight of people who never tried it.
2. Count successful requests out of all eligible requests. Separately count jobs completed in the tool out of all eligible jobs. One job can generate several requests.
3. Report “no eligible jobs” when the shift had none. Eight eligible jobs with no attempts is a different result: investigate access and workflow.
4. Expect `review-friction`. Reproduce with the matching case before changing policy.
5. The operations sponsor, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
