# A Forward Deployed Engineer's Masterclass

> **Course status:** Chapters 0–35 are available. Browse the [curriculum](COURSE_PLAN.md#course-sequence-and-coverage), [Units 23–35](PROGRESS.md#delivery-and-final-labs), [Northwind engagement](capstone/northwind-engagement/README.md) or [career and interview playbook](chapters/part5-delivery-capstone/35-career.md). Run `bash scripts/verify.sh` in Git Bash from this directory. See [local verification](VERIFY_LOCALLY.md) for optional checks.

This course prepares you to embed with customer teams, discover the operational problem behind a request, design and ship useful integrations, work through restricted deployment conditions, prove data quality, deliver safe AI capabilities where they fit, and transfer operations to the customer's team.

**Status:** public-ready course draft with 36 chapters and local verification coverage. The repository has no published release yet.

Every story and dataset is fictional. The central practice world is **Ledgerly**, a made-up finance operations environment, and the end-to-end capstone customer is **Northwind Freight & Finance**, also fictional. No student needs to research an external source to complete a lesson: each chapter will contain its instructions, context, rubric, test data, and references in the course repository. External citations support factual claims, but completion does not depend on browsing.

## Course prerequisites

- Basic programming and a small web app experience.
- Basic terminal and Git use.
- No enterprise customer experience required.
- Python 3 and SQLite for runnable exercises. The core path is offline; Docker, PostgreSQL, cloud subscriptions, and provider accounts are optional extensions only.

## Roadmap and study effort

Estimated effort below includes reading, artifacts, exercises, labs, and chapter projects. These are planning ranges. Track actual effort and adjust.

| Part | Units | Focus | Estimated learner effort |
|---|---:|---|---:|
| I. The FDE Role and Engagement Craft | 0–5 | Role, discovery, stakeholders, scope, demos, engagement running | 24–36 hours |
| II. Engineering for Customer Environments | 6–11 | Backend, SQL, debugging, constrained deployment, identity, reliability | 30–45 hours |
| III. Data and Integration | 12–17 | Protocols, dirty data, models, pipelines, legacy, reconciliation | 36–54 hours |
| IV. AI and LLM Solutions in Production | 18–25 | LLM fundamentals, tools, RAG, workflows, evaluation, safety, operations | 40–60 hours |
| V. Delivery, Handover and Capstone | 26–35 | Security, adoption, handover, cases, capstone, career practice | 70–100 hours |
| **Total** | **0–35** | Complete course | **200–295 hours** |

## Suggested 16-week plan

1. Weeks 1–2: Units 0–5; submit discovery, stakeholder, SOW, and customer communication artifacts.
2. Weeks 3–4: Units 6–11; complete backend, SQL, debug, offline deploy, access, and reliability labs.
3. Weeks 5–7: Units 12–17; run mock integrations, detect data defects, map entities, and reconcile totals.
4. Weeks 8–10: Units 18–25; run deterministic LLM, RAG, tool safety, and eval exercises.
5. Week 11: Units 26–29; create security, pilot, handover, postmortem, and feedback artifacts.
6. Weeks 12–13: Units 30–33; work the four staged engagement cases.
7. Weeks 14–16: Units 34–35; complete the Northwind capstone's simulated eight-week artifacts and prepare interview/portfolio evidence.

The capstone spans an eight-week fictional engagement; in a shorter calendar plan, preserve the week-by-week sequence of deliverables even when study sessions are compressed.

## Skills checklist: junior-to-mid FDE competency

Self-rate every statement twice: **Can explain** and **Can do with a new scenario**. “Can do” requires a submitted artifact or a passed lab, not only reading.

- [ ] I can distinguish customer statements, direct observations, and assumptions while finding the need behind a request.
- [ ] I can conduct discovery with users and security/IT stakeholders, map authority and influence, and track validation owners.
- [ ] I can write a scope with goals, non-goals, dependencies, risks, measurable acceptance, success measures, and change control.
- [ ] I can give a concise executive update that is evidence-based and makes decisions, owners, and dates clear.
- [ ] I can integrate a paginated/rate-limited API, webhook, and file drop without duplicate or partial processing.
- [ ] I can profile messy records, quarantine defects, preserve lineage, and explain reconciliation gaps neutrally.
- [ ] I can inspect unfamiliar SQL schemas and query plans, and follow a safe production-query process.
- [ ] I can prepare software for restricted networks with offline dependencies, per-environment configuration, health reporting, and rollback.
- [ ] I can request least-privilege access and work within customer approval/change processes.
- [ ] I can implement bounded timeouts/retries, idempotency, diagnostics, escalation, and a usable runbook.
- [ ] I can distinguish workflow from agent behavior and keep untrusted document text from controlling tools.
- [ ] I can evaluate retrieval and generation separately with golden cases, citations, domain review, and regression gates.
- [ ] I can set acceptance thresholds for probabilistic behavior and communicate limits without promising perfection.
- [ ] I can transfer operations to named customer owners and backups, run a recovery drill, and reduce single-person dependency.
- [ ] I can turn repeated field patterns into product feedback while preventing one-off customer hacks from becoming permanent forks.
- [ ] I can present a project with tradeoffs, evidence, failure/recovery, and learning in a technical interview.

## Start locally

To read the chapters in your browser, run `python -m http.server 8080 --bind 127.0.0.1` from `fde-masterclass/` and open [the course reader](http://127.0.0.1:8080/web/). See [reader instructions](web/README.md).

Start with [the verification guide](VERIFY_LOCALLY.md). For claims that depend on your tools, provider or policies, use the [manual fact-check worksheet](CHECK_YOURSELF.md).

From `fde-masterclass/`, use `python` if that's your Python command (as in the current Windows authoring environment) or `python3` where appropriate:

```bash
python world/generate.py --output world/generated --seed 20261223
python scripts/check-world.py
python -m unittest discover -s . -p 'test_*.py' -v
bash scripts/verify.sh
```

The world generator and core checks use the Python standard library. The mock REST service binds only to `127.0.0.1`. Tests use a deterministic LLM stub; they do not require API credentials and do not establish real model quality. `VERIFY_LOCALLY.md` includes safe learner-operated steps for optional Linux, Docker, PostgreSQL, Mermaid, or Azure checks. Never share or paste credentials.

## Learning materials map

- `COURSE_PLAN.md` — complete ordered curriculum and unit completion record.
- `STYLE.md` — learning, artifact, project, lab, sourcing, and verification standards.
- `PROGRESS.md` — checked environment and actual work/results to date.
- `VERIFY_LOCALLY.md` — safe local/optional cloud verification and reporting instructions.
- `SOURCES.md` — references for claims about real systems, standards, and history.
- `GLOSSARY.md` — course terms.
- `world/` — reproducible synthetic files, defect manifest, SQLite database, local API, and stub.
- `templates/` — professional customer artifacts and machine-checkable structure.
- `chapters/`, `exercises/`, `labs/`, `solutions/`, `calc/`, `capstone/` — curriculum content and evidence.

## Tests and checks

The single local quality gate is:

```bash
bash scripts/verify.sh
```

It regenerates the fictional world and runs the course checkers, unit tests, artifact checks, link checks, structure checks and five Northwind acceptance runs. `make check` runs the same gate where `make` is available. GitHub Actions runs `bash scripts/verify.sh` on pushes and pull requests.

## Known limitations and unverified items

- The local fixtures do not prove provider pricing, model quality, production identity behavior, customer authority, legal applicability or real deployment safety.
- Mermaid syntax is unverified when Mermaid CLI is unavailable. Run the command in [`VERIFY_LOCALLY.md`](VERIFY_LOCALLY.md).
- PostgreSQL, Docker, cloud, external identity and independent beginner-readability checks require the learner's approved environment or reviewer.
- The browser reader loads Mermaid, Highlight.js and Google Fonts from CDNs. The text and code remain available when those services are unavailable.

## Contributing and license

See [`CONTRIBUTING.md`](CONTRIBUTING.md), [`SECURITY.md`](SECURITY.md) and [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md). The repository is licensed under the MIT License.

## Safe cloud use

Cloud validation is optional and learner-operated. Use only a dedicated disposable test environment, budget and shutdown controls, least-privilege access, and synthetic fixtures. Budget alerts are not a hard spending cap. No cloud resources are created by this course's local scripts. Follow `VERIFY_LOCALLY.md`; do not provide credentials to the course authoring assistant.
