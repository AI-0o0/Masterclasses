# Communication packet — fictional Ledgerly review

This packet uses generated local fixtures only. It proposes a reviewer decision and does not imply customer acceptance, production readiness, or approval to use customer data.

## Files

- `demo-brief.md` — audience, question, boundary, evidence sequence, and requested decision.
- `decision-notes.md` — decision, actions, and open question with owners and dates.
- `status-update.md` — evidence-based status and an actionable owner request.

## Validate

From the course root:

```bash
python labs/ch04-communication/check.py solutions/ch04
python -m unittest discover -s labs/ch04-communication/tests -v
```

These checks inspect required fields only. Human review is still needed for factual accuracy, tone, and suitability for a real audience.
