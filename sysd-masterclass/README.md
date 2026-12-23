# System Design Masterclass

A written course for learning to design reliable, scalable backend systems from first principles. **Status: work in progress; Units 00–03 are present, while Units 04–41 and most required labs and projects are not yet authored. This repository is not a complete course.**

## Status

The 42-unit roadmap, 12-week plan, and 191-hour estimate below describe the intended course, not content that is already available. The current material includes four foundation chapters, three Python labs, calculation records, Unit 00–03 project and exercise answers, and repository verification scripts. Most theory coverage, case studies, the Ledgerly capstone, and most course labs remain incomplete.

## Prerequisites

You should be able to read and write basic code, use a command line, and have built at least one small web application backed by a database. You do not need prior distributed-systems or cloud-provider experience. Course labs use Python's standard library. Repository checks use Python, Bash, Make, pinned Node tooling for Mermaid, and either ShellCheck or Docker for shell lint. **Versions exercised in this audit:** Python 3.14.10, Node.js 26.14.0, npm 12.2.3, GNU Make 4.4.1. The package manifest declares Node.js >=22.13.0; the lower bound was not exercised locally.

## Install and quick start

From the repository root, install the pinned Python check tools and diagram-checking tools, then run the checks for content currently present:

```sh
python3 --version
python3 -m venv .venv
. .venv/bin/activate
python -m pip install --require-hashes -r requirements-dev.txt
node --version
npm ci
npx puppeteer browsers install chrome-headless-shell
make check
```

Course labs use only the Python standard library. The development-only tools in `requirements-dev.txt` run lint, strict type checks, and dependency audits. In the audited environment, `make check` passed with **76 calculations across 11 files**, **36 Markdown files with valid relative links**, **4 present chapters structurally valid**, **20 Mermaid diagrams parsed**, and **31 Python tests**. `make verify` is the full 42-unit course gate and currently fails because Units 04–41 and most required labs are absent.

## How to study

Read each chapter in order. Before opening a `<details>` answer, attempt the exercise and write assumptions down. Run every lab, inspect its tests and output, then change one input or failure and predict the effect. Keep a design notebook: requirements, estimates, decisions, failure modes, and what evidence would change each choice. Complete each chapter project before reading its model answer. The capstone is a design exercise, not a coding project.

## Roadmap and time budget

Hours are planning estimates for reading, labs, exercises, and the chapter project; case-study time assumes a written design, not only reading. A learner may need more time for the capstone.

| Unit | Chapter | Hours |
|---:|---|---:|
| 00 | How to Approach System Design | 3 |
| 01 | Estimation and Numbers | 4 |
| 02 | Performance Fundamentals | 4 |
| 03 | Availability and Reliability Math | 4 |
| 04 | Scalability Basics | 3 |
| 05 | Networking and Delivery | 4 |
| 06 | Load Balancing and Service Discovery | 4 |
| 07 | Caching | 5 |
| 08 | Databases I: Storage Engines and Modeling | 6 |
| 09 | Messaging, Queues and Streams | 5 |
| 10 | Storage, Search and Specialized Stores | 5 |
| 11 | Rate Limiting and Traffic Management | 4 |
| 12 | Distributed Systems Fundamentals | 4 |
| 13 | Replication | 5 |
| 14 | Partitioning | 5 |
| 15 | Consistency Models and CAP/PACELC | 5 |
| 16 | Time, Clocks and Ordering | 5 |
| 17 | Consensus | 6 |
| 18 | Transactions and Distributed Transactions | 7 |
| 19 | Resilience Patterns | 5 |
| 20 | Architecture Styles | 5 |
| 21 | Data Pipelines and Analytics Systems | 4 |
| 22 | Multi-Region, Disaster Recovery and Cells | 5 |
| 23 | Observability and Operations | 5 |
| 24 | Deployments and Migrations | 4 |
| 25 | Security, Privacy and Cost in Design | 6 |
| 26 | URL Shortener | 3 |
| 27 | Distributed Rate Limiter Service | 3 |
| 28 | Dynamo-Style Key-Value Store | 4 |
| 29 | Chat and Presence System | 4 |
| 30 | News Feed / Timeline | 4 |
| 31 | Notification System | 3 |
| 32 | File Storage and Sync | 4 |
| 33 | Search Autocomplete and Typeahead | 3 |
| 34 | Video Upload and Streaming Pipeline | 4 |
| 35 | Ticket Booking / Inventory Reservation | 4 |
| 36 | Ride-Hailing / Geo-Matching | 4 |
| 37 | Web Crawler and Distributed Job Scheduler | 4 |
| 38 | Metrics and Monitoring System | 4 |
| 39 | Payment Processing System | 5 |
| 40 | Ledgerly at Scale Capstone | 15 |
| 41 | Interview Playbook | 5 |

The current planned total is **191 hours across 42 units**; this is a scheduling estimate, not a promise of completion time.

## Suggested 12-week plan

At roughly 15–16 hours per week, use the chapter sequence as the spine and keep one weekly design review session.

| Week | Focus |
|---:|---|
| 1 | Units 00–01: framing, requirements, estimation and design docs |
| 2 | Units 02–04: latency, availability, scaling |
| 3 | Units 05–07: networking, balancing and caching |
| 4 | Units 08–11: data stores, messaging, search and rate limits |
| 5 | Units 12–14: failure, replication and partitioning |
| 6 | Units 15–18: consistency, time, consensus and transactions |
| 7 | Units 19–22: resilience, architecture, pipelines and regions |
| 8 | Units 23–25: operations, migrations, security and cost |
| 9 | Units 26–30: shortener, limiter, KV, chat and feeds |
| 10 | Units 31–35: notifications, files, search, video and inventory |
| 11 | Units 36–39: ride matching, crawler, metrics and payments |
| 12 | Unit 40 capstone and unit 41 interview practice; reserve time for a mock review |

## Skills checklist

Use this as a competency check, not a memorization list. A junior-to-mid engineer should be able to explain a choice, calculate its rough cost, name the failure mode, and say what would change the choice.

- [ ] Turn a vague prompt into functional/non-functional requirements, explicit assumptions, SLOs and a bounded scope.
- [ ] Estimate average and peak QPS, storage growth, bandwidth, read/write mix, capacity headroom and cost per request.
- [ ] Explain latency percentiles, fan-out tail amplification, Little’s Law, queue saturation and bottleneck analysis.
- [ ] Calculate availability for serial and parallel dependencies and explain correlated failure and error budgets.
- [ ] Choose among SQL, document, key-value, wide-column, search, graph and time-series stores from access patterns and invariants.
- [ ] Explain cache behavior, invalidation, stampedes, hot keys and why cached values are not automatically authoritative.
- [ ] Explain queue/log semantics, ordering scope, retry behavior, idempotency and the limits of “exactly once.”
- [ ] Explain replication modes, quorum intersection, lag anomalies, shard strategies and rebalancing costs.
- [ ] Explain linearizability, causal/eventual consistency, CAP/PACELC, and identify an anomaly a user can observe.
- [ ] Explain why wall clocks do not establish a safe total order; compare Lamport, vector and hybrid clocks.
- [ ] Explain what consensus protects, how Raft elects and replicates, and why managed consensus is usually preferable.
- [ ] Identify transaction anomalies and choose among serializable transactions, locks, outbox, 2PC and sagas.
- [ ] Design timeouts, bounded retries, jitter, budgets, breakers, bulkheads and overload behavior.
- [ ] Plan multi-region recovery with explicit RPO/RTO, residency, conflict policy and tested failover.
- [ ] Define useful SLIs, RED/USE signals, burn-rate alerts, rollout safety and rollback conditions.
- [ ] Threat-model tenant boundaries and money movement; explain key management, audit and abuse controls.
- [ ] Produce a professional design with diagrams, capacity math, failure table, alternatives, ADRs and open questions.
- [ ] Present a design in 45 minutes, preserving time for requirements, math, failure analysis and tradeoffs.

## Theory self-assessment

After the corresponding chapters, explain these without relying on slogans: how availability nines compose; why p99 fan-out is worse than a single dependency’s p99; what `R+W>N` does and does not guarantee; how a stale replica violates read-your-writes; why CAP is about behavior during a partition; why timestamps can lose updates; how Raft safety survives leader changes; why 2PC can block; what a saga compensation cannot undo; how idempotency changes retry safety; why unbounded retries and queues amplify overload; how expand/contract migrations permit mixed versions; and how cell boundaries reduce blast radius.

## Verification

`make check` validates the material currently present: Ruff lint/format, strict mypy checks, Python compilation, shell syntax, verifier regression tests, lab tests and deterministic output, calculation records, links, present-chapter structure, Mermaid diagrams, and npm/Python dependency audits. `make verify` runs the stricter course-completeness gate across all 42 units and labs; it is expected to fail until the missing curriculum is written. If the Mermaid browser cannot be installed, see `VERIFY_LOCALLY.md`; the diagram check exits nonzero instead of treating unavailable parsing as success.

## Repository map

- `chapters/`: planned 42-unit sequence; currently Units 00–03 are present.
- `labs/`: deterministic standard-library labs for Units 01–03.
- `calc/`: machine-readable assumptions and checked calculations for present units.
- `exercises/` and `designs/`: prompts and separate model answers for present units.
- `capstone/ledgerly-at-scale/`: contains a status note; the planned Ledgerly design, ADRs, failure analysis, and invariant simulator are missing.
- `scripts/`: verification commands.
- `COURSE_PLAN.md`, `STYLE.md`, `SOURCES.md`, `GLOSSARY.md`, `PROGRESS.md`: shared course contracts and handoff state.

## Known limitations and unverified items

- The course is substantially incomplete: Units 04–41, most labs, the case studies, Ledgerly capstone, and corresponding theory coverage are missing. The strict `make verify` gate does not pass until these are added.
- The content and labs have been exercised on Python 3.14.10. Python's lowest supported version has not been declared or tested. Node.js 26.14.0 was tested; Node.js 22.13.0 is declared as the minimum by the Mermaid tooling but was not run locally.
- `npm audit` covers the pinned Mermaid authoring toolchain; it does not make claims about unlisted dependencies that later chapters may add.
- This course directory is intended to be published as the root of its own repository. In the current parent worktree it is nested under another Git repository, so the nested `.github/workflows/quality.yml` will only run after this directory is published as a repository root. No badge is shown until that workflow is active there.
- The current checkout is nested in a parent repository. Review the author name and email in the parent repository history before making that history public; see `AUDIT_REPORT.md`.
