# System Design Masterclass — Course Plan

## Purpose and completion standard

This plan describes the intended 42-unit, exercise-first course for a learner who can program and has built a small web application, but has not designed a system at scale. The repository is incomplete: Units 00–03 are present; Units 04–41 are not. Unit 03 and all earlier present units pass the present-content check, but the full completeness gate remains blocked by missing chapters and labs. The completion standard is that a learner can estimate load and cost, reason about failure and consistency, justify alternatives, produce a reviewable design with ADRs, and communicate a design in an interview. Progress is recorded only after commands have run and their output was inspected.

Every chapter is a separate unit. Do not merge adjacent curriculum numbers to reduce scope. A chapter can contain multiple named concept sections. Each concept section must include an explanation, diagram, worked numbers, alternatives and costs, a failure walkthrough, a lab or verified calculation, misconceptions, a 10x/100x note, and (for every matrix topic) 3–5 interview questions with answers in `<details>`. Every chapter also has the shared chapter template, exercises with separate linked model answers, a complete design project and model answer, recap, quiz, and sourced further reading.

## Unit sequence and wave plan

The curriculum has 42 units, numbered 00–41. Work proceeds in the given order, one chapter per unit. Separate authors may draft independent units in parallel only within the currently active wave; each unit must pass its own verification and audit before it is marked complete. Cross-chapter consistency review closes each wave.

| Wave | Units | Scope | Exit gate |
|---|---:|---|---|
| 0 | 00–02 | Approach, design documents and ADRs; estimation and numbers; performance fundamentals | Complete: framework, estimation conventions, and foundational performance models established; estimates have reproducible calculation records |
| I | 03–04 | Availability and reliability; scalability | Unit 03 complete; Unit 04 remains. Close the wave after scalability theory and deterministic labs are verified |
| II | 05–11 | Networking; load balancing; caching; databases; messaging; storage/search; rate limiting | Building-block decisions include concrete access patterns, costs and failure handling |
| III | 12–18 | Failure models; replication; partitioning; consistency; time; consensus; transactions | Theory coverage audit passes, including specified consensus, clocks, transaction and idempotency labs |
| IV | 19–25 | Resilience; architecture; pipelines; multi-region; observability; deployments; security/privacy/cost | Operational, migration and security design checks pass |
| V | 26–39 | URL shortener through payment processing case studies | All 14 case studies use the exact 15-heading framework and full project rubric |
| VI | 40–41 | Ledgerly capstone; interview playbook | Capstone requirements, 12+ ADRs, 25+ failures, incident exercises, threat model, cost model and multi-seed invariant simulator pass; interview playbook complete |

### Unit map

| No. | Part | Chapter |
|---:|---|---|
| 00 | I — Foundations | How to Approach System Design |
| 01 | I — Foundations | Estimation and Numbers |
| 02 | I — Foundations | Performance Fundamentals |
| 03 | I — Foundations | Availability and Reliability Math |
| 04 | I — Foundations | Scalability Basics |
| 05 | II — Building Blocks | Networking and Delivery |
| 06 | II — Building Blocks | Load Balancing and Service Discovery |
| 07 | II — Building Blocks | Caching |
| 08 | II — Building Blocks | Databases I: Storage Engines and Modeling |
| 09 | II — Building Blocks | Messaging, Queues and Streams |
| 10 | II — Building Blocks | Storage, Search and Specialized Stores |
| 11 | II — Building Blocks | Rate Limiting and Traffic Management |
| 12 | III — Distributed Systems Theory | Distributed Systems Fundamentals |
| 13 | III — Distributed Systems Theory | Replication |
| 14 | III — Distributed Systems Theory | Partitioning |
| 15 | III — Distributed Systems Theory | Consistency Models and CAP/PACELC |
| 16 | III — Distributed Systems Theory | Time, Clocks and Ordering |
| 17 | III — Distributed Systems Theory | Consensus |
| 18 | III — Distributed Systems Theory | Transactions and Distributed Transactions |
| 19 | IV — Patterns and Operations | Resilience Patterns |
| 20 | IV — Patterns and Operations | Architecture Styles |
| 21 | IV — Patterns and Operations | Data Pipelines and Analytics Systems |
| 22 | IV — Patterns and Operations | Multi-Region, Disaster Recovery and Cells |
| 23 | IV — Patterns and Operations | Observability and Operations |
| 24 | IV — Patterns and Operations | Deployments and Migrations |
| 25 | IV — Patterns and Operations | Security, Privacy and Cost in Design |
| 26 | V — Case Studies | URL Shortener |
| 27 | V — Case Studies | Distributed Rate Limiter Service |
| 28 | V — Case Studies | Dynamo-Style Key-Value Store |
| 29 | V — Case Studies | Chat and Presence System |
| 30 | V — Case Studies | News Feed / Timeline |
| 31 | V — Case Studies | Notification System |
| 32 | V — Case Studies | File Storage and Sync |
| 33 | V — Case Studies | Search Autocomplete and Typeahead |
| 34 | V — Case Studies | Video Upload and Streaming Pipeline |
| 35 | V — Case Studies | Ticket Booking / Inventory Reservation |
| 36 | V — Case Studies | Ride-Hailing / Geo-Matching |
| 37 | V — Case Studies | Web Crawler and Distributed Job Scheduler |
| 38 | V — Case Studies | Metrics and Monitoring System |
| 39 | V — Case Studies | Payment Processing System |
| 40 | V — Capstone | Ledgerly at Scale |
| 41 | V — Interview Practice | Interview Playbook |

## Theory coverage matrix

The following named topics each need an individually titled concept section, even when multiple sections live in one chapter. The coverage audit must map each item to the chapter section, diagram, worked calculation, tradeoff table, failure scenario, lab/calculation, misconception callout, and interview questions. Related headings do not count as coverage unless every required element is present.

### Foundations

- Requirements: functional/non-functional, clarifying questions, scope control, SLI/SLO/SLA and error budgets.
- Back-of-envelope estimation: average/peak QPS, storage growth, bandwidth, read/write ratio, powers of two, latency numbers, caveats and sources.
- Latency/throughput/bandwidth; percentiles and tail latency; fan-out and hedging; Little’s Law; queueing and saturation.
- Availability: nines, serial/parallel composition, MTTR/MTBF, correlated failures and dependency multiplication.
- Scalability: vertical/horizontal, stateless/stateful, bottleneck analysis, Amdahl’s Law and Universal Scalability Law awareness.

### Building blocks

- Networking: DNS, TCP/UDP, TLS cost, HTTP/1.1/2/3, long polling/WebSockets/SSE, CDN and anycast.
- Load balancing: L4/L7, round robin, least connections, consistent hashing, power of two choices, health checks, draining, sticky sessions, global balancing.
- Caching: cache-aside/read-through/write-through/write-back/write-around, TTL/invalidation, stampede and mitigations, hot/negative keys, consistency, LRU/LFU/ARC, tiers and CDN.
- Databases: relational/document/wide-column/key-value/graph/time-series/search, B-tree/LSM amplification, index types/cost, query planning, pooling and SQL default.
- Queues/streams: queue vs log, partitions, groups, ordering, backpressure, DLQ/poison messages, delivery semantics, idempotency.
- Blob/object/file storage, chunking, erasure coding vs replication awareness.
- Search: inverted indexes, tokenization, ranking and freshness.
- Rate limiting: token/leaky/fixed/sliding algorithms and distributed consistency tradeoffs.

### Distributed systems theory

- Failure models and eight fallacies; partial failure; timeout difficulty.
- Replication: single/multi-leader/leaderless, quorums and `R+W>N`, sloppy quorums/hinted handoff, lag anomalies, failover/split brain/fencing.
- Partitioning: range/hash/directory, consistent hashing and virtual nodes, hot shards, resharding, secondary indexes and cross-shard work.
- Consistency: linearizable/sequential/causal/eventual, session guarantees, practical anomalies, CAP and PACELC.
- Time/order: wall clocks, skew/drift, NTP, Lamport/vector/HLC, TrueTime concept, timestamp/LWW hazards.
- Consensus: FLP, Paxos intuition, Raft election/replication/safety/membership, ZooKeeper/etcd use and build-vs-buy.
- Transactions: ACID/isolation anomalies, SI/serializability, 2PL/MVCC, optimistic/pessimistic locking, 2PC blocking, sagas/compensations, outbox/CDC/dual writes.
- Idempotency and retries; distributed locks/leases/fencing/Redlock debate; gossip and phi accrual; CRDTs; Bloom, HyperLogLog and count-min sketch.

### Patterns and operations

- Reliability: deadlines/timeouts, exponential backoff+jitter, retry storms/budgets, breakers, bulkheads, shedding, degradation, backpressure and hedging.
- Architecture: monolith/modular monolith/microservices, discovery/gateway/BFF, event-driven, CQRS/event sourcing, strangler migrations.
- Pipelines: batch/stream, lambda/kappa awareness, practical exactly-once, late data/watermarks, lake/warehouse awareness.
- Multi-region/DR: active-passive/active-active, RPO/RTO, residency/conflict resolution/drills and cells.
- Observability: RED/USE, logs/traces/cardinality, symptom alerts, burn rate, on-call, incident response and blameless postmortems.
- Deployment: rolling/blue-green/canary/flags, expand-contract migrations, compatibility and API versions.
- Security/cost: authN/authZ, tenant isolation, secrets/encryption/KMS, abuse limits, PII/PCI-DSS/GDPR constraints, STRIDE, cost/request/egress, overengineering and build-vs-buy.

## Lab and calculation inventory

Each lab is `labs/chNN-name/` and contains `README.md`, standard-library-only `main.py`, `tests/test_*.py` using `unittest`, and deterministic `expected-output.txt`. Fixed seeds are explicit. `scripts/verify.sh` runs each test and diffs captured output against the stored fixture. Simulations must explain what their simplified model omits.

Mandatory lab families: estimation; queueing; availability Monte Carlo; L4/L7 or balancing algorithm comparison; LRU/cache stampede with and without coalescing; tiny B-tree/LSM comparison; idempotent queue consumer; tiny search; Bloom false positives; HyperLogLog and count-min sketch; token/sliding-window limiters; replication lag and read-your-writes; quorum reads/writes; consistent hash ring redistribution; consistency anomalies/checker; Lamport/vector/HLC; last-write-wins loss; Raft election/log replication with message loss/partitions; lost-update/write-skew isolation; 2PC blocking; saga compensation; outbox/idempotency; retry storm and retry budget; circuit breaker; event sourcing; stream window/watermark; SLO burn-rate calculation; and the Ledgerly invariant simulator.

Every prose estimate is mirrored in a machine-readable `calc/` record and recomputed by `scripts/check-math.py`. Each value has a formula, units, explicit numbered assumptions, and sensible rounding. Markdown embeds stable calculation identifiers so prose and computed results can be compared. The capstone cost model uses dated, cited unit-price assumptions or is explicitly labeled a scenario rather than a market quote.

## Project and case-study standards

Every chapter project includes the full project specification in `STYLE.md`, a learner prompt under `exercises/` or the chapter, and a model answer in `designs/` (case-study answers may be in the chapter). The model answer must produce every requested deliverable and state rejected alternatives and what evidence would change the decision. The 14 case studies use precisely the 15 headings and order specified in the user brief. The capstone uses the complete Ledgerly starting/target states, staged deliverables, simulator, ADRs, incident exercises, STRIDE threat model, migration plan and review critique.

## Verification and completion gates

`make check` verifies files currently present: Ruff lint/format, strict mypy checks, Python compilation, Bash syntax, unit tests, each lab's tests and expected output, calculation records, relative links, present-chapter structure, Mermaid diagrams, and npm/Python dependency advisories. `make verify` (also `bash scripts/verify.sh`) is the full 42-unit course-completeness gate; it is expected to fail until all planned chapters and labs exist. Mermaid validation must run successfully; an unavailable parser is a failure, never a pass. Never infer a pass from file presence. A checklist item becomes complete only after the relevant command output has been observed.

Each unit gate: (1) prose and linked artifacts complete; (2) lab and calculation commands run; (3) exact chapter and case-study headings audited; (4) matrix elements checked; (5) factual claims sourced; (6) links and diagrams checked; (7) `COURSE_PLAN.md` and `PROGRESS.md` updated; (8) unit-only commit created where repository state allows it. The course directory currently sits inside a parent worktree; commits must stage only this course path and must not include sibling work.

## Completion checklist

- [ ] All 42 chapters are written in order and pass the chapter template.
- [ ] Every named theory topic is mapped and passes all required elements.
- [ ] Every requested lab has README, deterministic implementation, tests and expected output; all pass.
- [ ] All prose estimates reconcile with `calc/` through `check-math.py`.
- [ ] All relative links and all Mermaid diagrams validate, or are explicitly documented as environment-blocked.
- [ ] Every case study uses the exact framework and every project has a complete rubric and model answer.
- [ ] Capstone simulator passes across many seeds for the correct design and catches at least two deliberately broken designs.
- [ ] `README.md`, `GLOSSARY.md`, `SOURCES.md`, `VERIFY_LOCALLY.md`, and all scripts are complete.
- [ ] `scripts/verify.sh` passes; any blocked check is identified with evidence and exact local commands.
