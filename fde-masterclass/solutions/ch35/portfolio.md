# Worked portfolio entry — Northwind recovery drill

**Context:** Course simulation. A finance operator might lose confirmation after reviewing a discrepancy. Submitting the same review again could make the audit history misleading.

**Decision:** Bind the review to the compared evidence and use a unique key across invoice, revision and action. Include requester and reviewer in the record. A client-side disabled button alone cannot protect against a restart.

**Reproduction:** Run `python capstone/northwind-engagement/acceptance.py` from the course root after generating the fixtures. Inspect `test_atomic_recovery_and_restart`: the interrupted transaction leaves no record, the authorized retry commits, and reopening the database returns duplicate for the same request.

**Limitations:** The lab simulates identity and controls a local SQLite transaction. It does not exercise a production ledger, distributed snapshot consistency or real identity revocation. A deployment review would need evidence for each.

## Panel response — fictional role play

**Interviewer:** The sponsor wants you to clear the invoice automatically. How do you respond?

**Candidate:** I would ask the controller to walk through the last disputed payment. In this exercise the first component appears short, but the remaining component closes the gap. I would show the grouped evidence, ask Treasury to confirm batch finality and offer a read-only exception queue. The controller retains approval. Before allowing any record change I would require a current snapshot, independent authorization, a stable decision key and a recovery drill.

**Follow-up:** What did you personally build? Describe only work you actually completed. If you ran the reference, say so and identify the independent test or extension you contributed. A useful extension is a regression case where source access is revoked between display and approval.

## Growth plan

For field engineering practice, lead a discovery rehearsal and defend the owner handoff. For platform work, extract a generic cursor reader and prove its contract across adapters. For technical leadership, coach another learner through an incident and compare independent decisions. Ask for feedback on where the evidence stopped supporting your recommendation.
