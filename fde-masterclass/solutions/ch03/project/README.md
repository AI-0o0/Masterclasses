# Bounded scope and estimate packet — fictional Ledgerly pilot

This reference is one defensible answer based on the supplied fictional discovery context. It does not imply that Ledgerly has authorized access or agreed to the proposed work.

## Files

- `sow.md` — bounded outcome, responsibilities, risks, acceptance, and change path.
- `estimate.md` — conditional effort range and named uncertainty.
- `decision-log.md` — safe first slice and open approval gates.

## Validate

From course root:

```bash
python labs/ch03-scoping/check.py solutions/ch03/project
python -m unittest discover -s labs/ch03-scoping/tests -v
python scripts/check-math.py
```

These checks are structural and arithmetic only. They do not establish customer acceptance, estimation accuracy, legal sufficiency, or production readiness.

## Self-review checklist

- [x] The request and evidenced need are distinct.
- [x] Goals have observable acceptance evidence and a decision owner or visible owner gap.
- [x] Non-goals exclude writes, live access, and unsupported outcome claims.
- [x] Each material assumption/dependency has an owner, validation trigger, impact, and fallback.
- [x] Effort is a fictional, conditional range in person-days and is not described as calendar duration.
- [x] The first slice is reversible and has a stop condition and human reviewer.
- [x] Scope change requires an authorized decision; silence does not approve.
