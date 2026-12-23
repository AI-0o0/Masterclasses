# Style and Authoring Standards

## Teaching voice

Write for a curious engineer who knows basic programming but has not operated a large system. Start from the naive design, identify the constraint that breaks it, quantify the break, then compare realistic alternatives. Explain each decision as options considered, deciding constraint, accepted tradeoff, and evidence that would change the decision. Reason from assumptions; never present one architecture as universally correct.

Use direct prose, concrete domains (payments, orders, messaging, media), and units on every number. Distinguish guarantees from common behavior and from appearances. Mark assumptions explicitly and number them. Round only after showing the formula. All timing and hardware figures are approximate and workload- and hardware-dependent. Cite source-derived figures with title, author/organization, year, and a caveat. Do not invent facts or incident anecdotes.

## Markdown and callouts

- Use ATX headings and fenced code blocks with a language tag (`python`, `sql`, `yaml`, `mermaid`, or `text`).
- Use the callout forms `> **Tip:**`, `> **Warning:**`, `> **Rule of Thumb:**`, `> **Interview Question:**`, `> **Tradeoff:**`, and `> **Real-World Failure:**`. A real incident callout requires a source; otherwise describe a clearly fictional exercise.
- Put interview model answers and chapter quiz answers inside `<details><summary>...</summary>` blocks so the learner can try first. Keep model project answers in their specified separate file.
- Link glossary terms on first meaningful use per chapter. Glossary entries define a term once and point to primary chapters; avoid duplicate definitions.
- Every diagram has a sentence caption, and a legend if symbols, arrow styles, colors or shorthand are non-obvious. Prefer Mermaid flowcharts and sequence diagrams that render in GitHub.

## Chapter template and required section order

Every chapter starts with these headings, in order: `# NN. Title`; `## Overview`; `## Learning Objectives`; then one or more `## Concept: ...` sections. Concept sections contain, in this order: plain-language mental model; Mermaid/ASCII diagram and caption/legend; `### Numbers and worked example`; `### Tradeoffs`; `### Failure walkthrough`; `### Lab or verified calculation`; `### Common misconceptions`; `### What breaks at 10x and 100x`; and, for matrix topics, `### Interview questions` with 3–5 answered questions in collapsed details. An explicitly named matrix topic gets its own concept section.

Between concept sections, include 2–4 `## Mid-chapter exercise: ...` sections. Each states the task, requirements, what a good answer includes, a hint, and difficulty; link the model answer under `exercises/chNN/`. Finish with `## Chapter design project`, `## Recap` (5–10 takeaways), `## Self-check quiz` (five questions including a numeric estimate and failure case, with collapsed answers), and `## Further reading` linked to exact `SOURCES.md` entries.

Each design project includes: problem and goals; numbered functional requirements; non-functional targets; scale assumptions and derivations; exact deliverables (API, data model, capacity estimate, diagram, deep dives, failure analysis, ADRs); ordered milestones with prompts but not solutions; a rubric with rows for requirements, estimation, data model, scalability, consistency, failures, operations, security, cost and communication and columns `Missing`, `Partial`, `Solid`, `Excellent`; self-review questions; 2–3 stretch goals; and a complete model answer in `designs/` or the case-study chapter.

## Case-study framework

Every case-study chapter must use these 15 headings in this exact order and spelling. Additional subsections belong under them.

1. `## Problem and scope (what is in and out)`
2. `## Requirements (functional, non-functional with targets)`
3. `## Estimation (traffic, storage, bandwidth, with derivations)`
4. `## API design`
5. `## Data model and storage choice (with alternatives rejected)`
6. `## High-level architecture (Mermaid diagram)`
7. `## Deep dives (2-4 hardest parts, each with tradeoffs and numbers)`
8. `## Consistency, ordering, and idempotency decisions`
9. `## Failure modes and mitigations (a table: failure, impact, detection, mitigation)`
10. `## Scaling path (what you build first, what changes at 10x and 100x)`
11. `## Security and abuse considerations`
12. `## Observability and SLOs`
13. `## Cost sketch`
14. `## What we deliberately did not build, and alternatives`
15. `## Interview variant: how to present this in 45 minutes (timeline and pitfalls)`

Each case study also includes learning objectives, 2–4 interleaved exercises with separate model answers, a full project specification/rubric, 5–10 recap items, a five-question quiz and sourced further reading.

## Estimation and calculation conventions

For each estimate, show numbered assumptions first. Use decimal units for product-facing storage unless explicitly stated (`1 GB = 10^9 bytes`, `1 TB = 10^12 bytes`) and binary units only when labeled (`GiB`, `TiB`). State whether rates are average or peak. A useful baseline format is `1,000,000 requests/day ÷ 86,400 s/day ≈ 11.6 requests/s average; at an assumed 5× peak factor ≈ 58 requests/s peak`. Do not imply the factor is universal.

Every checked calculation is described in Markdown with an identifier, for example `<!-- calc: ch01.daily_qps -->`, immediately before a concise machine-checkable result line such as `**Verified result:** average_qps=11.5741; peak_qps=57.8704 requests/s.` The matching data file in `calc/` provides inputs, formula, units and expected outputs. `scripts/check-math.py` recomputes, matches IDs, and checks displayed values to the stated tolerance. No important prose number may exist only in code.

Latency tables must state that values vary by hardware, software, load, network and era. Cite the exact source and year, and do not use a source table as a service-level guarantee. State whether bandwidth uses decimal bits/bytes and include protocol/encoding overhead assumptions where relevant. Cost estimates identify region, date, unit price and source; absent a verified quote, use scenario variables and label the result illustrative.

## Diagram standards

- Diagram one decision or flow at a time. Use meaningful node names and label important boundaries, synchronous calls, durable writes, and asynchronous delivery.
- Add a caption after each diagram and define non-obvious symbols/abbreviations in a legend.
- Mermaid diagrams must be valid with `mmdc` (or explicitly listed as unverified with exact commands in `VERIFY_LOCALLY.md`). Keep labels simple; quote labels with punctuation; avoid unsupported HTML.
- Avoid implying exactly-once delivery, zero latency, or atomic cross-system behavior unless the depicted mechanism and boundary actually provide it.

## Lab standards

Every `labs/chNN-name/` has `README.md`, `main.py`, `tests/test_*.py`, and `expected-output.txt`. Python 3 standard library only. Use fixed, documented seeds and deterministic iteration/output. A lab README gives prerequisites, command, expected behavior, what is simplified, and a change-the-model exercise. Tests use `unittest` so a fresh Python install is enough. A lab that compares variants must expose the failure or metric difference in output; tests must assert invariants, not mirror source lines.

## Sources and claim discipline

Maintain a numbered bibliography in `SOURCES.md` with exact titles, authors/organizations, years, source type and stable citation details. Chapter reading lists link by source ID. Any claim about an actual company or product must be phrased as publicly described in a cited source. Prefer papers, standards, official docs and foundational books. If an exact title/year cannot be checked, do not guess: state the uncertainty in `VERIFY_LOCALLY.md` and avoid relying on the claim.

## Design documents and ADRs

Use this design-document outline for projects, case studies and capstone model answers: title/status/authors/date; problem and scope; assumptions; requirements and SLOs; estimates; API; data model; architecture diagram; deep dives; consistency and ordering; failure analysis; scaling; security/privacy; observability; cost; migration/operations; rejected alternatives; open questions; references; and ADR index.

An ADR uses: `# ADR-NNN: decision title`; status/date; context and constraints; decision; alternatives considered; consequences (benefits, costs, failure modes); evidence/assumptions; and reconsideration trigger. Make at least 12 distinct ADRs for Ledgerly. An ADR records a decision and its reasoning; it is not a substitute for the full design.

## Review checklist

Before a chapter is complete, verify that all its named topics have separate sections; assumptions and units are visible; choices include alternatives and the cost of being wrong; every failure case has a detection and recovery path; links point to files that exist; sources are exact; labs and expected outputs run; math agrees with `calc/`; Mermaid validates; the quiz and project are complete; and no unverified item is marked done.
