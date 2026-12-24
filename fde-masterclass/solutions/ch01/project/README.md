# Reference solution: Chapter 1 discovery project

This packet is one defensible interpretation of the fictional `labs/ch01-discovery/transcript.md`; it is not the only valid answer. It intentionally separates what participants reported from direct observation, keeps unknowns visible, assigns validation owners, and recommends only a conditional read-only slice.

## Files

- `discovery-notes.md` — reported workflow, evidence, and unanswered questions.
- `assumptions-log.md` — six testable assumptions with owners and validation plans.
- `stakeholder-map.md` — role hypotheses, evidence confidence, and engagement plan.
- `discovery-decision.md` — scoped first-slice proposal, non-goals, risks, and decision gate.

## Validate

From the course root:

```bash
python labs/ch01-discovery/check.py solutions/ch01/project
```

The checker confirms required headings and ownership/validation fields. It does not prove the interpretation is correct or authorize customer data access.

## Self-review checklist

- [x] Statements are attributed to transcript roles; no live observation is claimed.
- [x] Unknowns have owners or an explicit escalation path.
- [x] The need is phrased as a hypothesis, not assumed from the requested solution.
- [x] The proposed slice is read-only and makes no financial changes.
- [x] Success claims are deferred until the baseline and evaluation criteria are agreed.
- [x] Security approval precedes any live connection or data transfer.
