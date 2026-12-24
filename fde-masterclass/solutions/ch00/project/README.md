# Chapter 0 Project Submission Guide

## Project context

Complete the role charter and decision log for the fictional Ledgerly Freight Finance scenario in Chapter 0. Use only scenario evidence and generated synthetic fixtures. No real customer access is in scope.

## Validation commands

From the course root:

```bash
python labs/ch00-role-charter/check.py solutions/ch00/project/role-charter.md
python -m unittest discover -s labs/ch00-role-charter/tests -v
```

The first command validates required sections and read-only boundaries. The tests include a passing reference artifact and a negative case that removes the boundary language. A structural pass is not proof of sound judgment; apply the chapter rubric as well.

## Submission checklist

- `role-charter.md` names the customer context, FDE boundaries, customer decision owners, evidence categories, first slice, security/access boundary, escalation, handover and review trigger.
- `decision-log.md` records decision, alternatives, evidence, owner, validation, and revisit condition.
- No production write is authorized; no credentials or real data are included.
- At least one assumption has an owner and validation plan.
