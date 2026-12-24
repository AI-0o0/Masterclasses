# Reference solution: Chapter 2 stakeholder and trust packet

This is one plausible packet derived only from the fictional Chapter 1 interview. It leaves missing authority visible rather than filling gaps with invented customer facts.

## Files

- `stakeholder-map.md` — roles, decision-specific influence hypotheses, evidence confidence, trust actions, channels, and escalation.
- `status-update.md` — evidence-based amber update, decisions and owners, risks, safe next steps, and customer impact.

## Validate

From course root:

```bash
python labs/ch02-stakeholders/check.py solutions/ch02/project
```

The checker confirms required sections and selected fields only. It does not establish real-world authority or grade judgment.

## Self-review checklist

- [x] Roles come from the supplied fictional transcript or are explicitly marked unresolved.
- [x] Influence is decision-specific and a working hypothesis.
- [x] Decisions and risks have role owners and due triggers.
- [x] Access remains behind customer approval; no bypass is proposed.
- [x] User workflow remains unchanged while discovery continues.
- [x] Sponsor, user, data owner, gatekeeper, reviewer, and future operator concerns are distinguished.
- [x] The update does not claim measured benefits or production validation.
