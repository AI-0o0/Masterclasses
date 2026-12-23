# Assignments, questions, and evidence

Answer from your own run before reading the hints. A command result is evidence; a paragraph without an observed result is a hypothesis.

## Chapter 1 - delivery system

Assignment: draw the Notes API path from commit to production. Define lead time, deployment frequency, change failure rate, and time to restore with exact start and end events.

Questions: Why does trunk-based development require fast CI? Which metric improves when rollback time improves? Who owns an error seen after deployment?

Evidence: diagram, four metric definitions, and one short-lived branch transcript.

Hint: ownership follows the service; metrics describe system behavior.

## Chapter 2 - production boundary

Assignment: map `https://api.example.test/notes` through DNS, TCP ports, TLS, proxy, API, and database.

Questions: Why should PostgreSQL not be public? What does HTTP 503 mean here? What is the difference between a port and a process?

Evidence: Mermaid diagram and `/health` result.

Hint: a useful health check includes the dependency needed to serve work.

## Chapter 3 - reproducible runtime

Assignment: build the image, run Compose, create two notes, restart without `-v`, and prove the notes remain. Explain why `down -v` is destructive.

Questions: What makes this image immutable? Why does the API use `db` instead of `localhost`? What is the difference between a named volume and an image layer?

Evidence: `docker compose ps`, health, notes, and image-user output.

Hint: `localhost` is relative to the process network namespace.

## Chapter 4 - CI trust boundary

Assignment: run CI on a pull request, intentionally fail one test, observe the red check, then restore it.

Questions: Why are pull-request jobs a poor place for production credentials? What does read-only contents permission reduce? Why should scanner failures block releases?

Evidence: green run, red run, and no secret in logs.

Hint: CI proves properties of a commit; untrusted code should not receive deploy authority.

## Chapter 5 - delivery and rollback

Assignment: create a release record for two image digests, promote one to staging, fail a health check on paper, and execute rollback.

Questions: Why is a digest stronger than `latest`? What migration property makes rollback safer? What belongs outside the image?

Evidence: commit, digest, environment, check, operator, and rollback digest.

Hint: expand/contract migrations keep old and new versions compatible.

## Chapter 6 - infrastructure graph

Assignment: run `terraform fmt`, `init -backend=false`, `validate`, and `plan`. Save the plan and list billable resources.

Questions: What does state identify? Why pin providers? What is the difference between plan and apply?

Evidence: output, reviewed plan, lock file, and teardown transcript.

Hint: state is not a secret store and needs protection.

## Chapter 7 - controlled rollout

Assignment: choose rolling, blue-green, canary, or a flag for three changes. Give each a measurable gate and previous version.

Questions: When does blue-green double capacity? Why can a low-traffic canary be weak? How do stale flags become risk?

Evidence: decision table with pattern, gate, rollback, and cleanup owner.

Hint: rollout controls blast radius; it does not replace compatibility testing.

## Chapter 8 - observable service

Assignment: build a dashboard with request rate, 5xx rate, p95 latency, and health. Query logs by `app` and trigger the alert with a controlled failure.

Questions: Why should request ID not usually be a Loki label? What differs between metric and log? Why does an alert need an owner and runbook?

Evidence: dashboard, Loki query, and firing/resolved alert events.

Hint: high-cardinality labels create many streams and increase cost.

## Chapter 9 - secure recovery

Assignment: write a threat model, SLO, incident runbook, and postmortem for a database outage. Simulate alert and rollback in staging.

Questions: Why prefer OIDC to a long-lived AWS key? What is an error budget used to decide? What belongs in a blameless postmortem?

Evidence: threat table, SLO calculation, timeline, impact, mitigation, cause, and owned actions.

Hint: improve system conditions and controls instead of assigning blame.

## Chapter 10 - capstone defense

Assignment: demonstrate every capstone criterion or attach evidence. Explain one decision changed after a test, plan, metric, or cost warning.

Questions: What is the first rollback signal? Which resource would you destroy first during a cost spike? How does production prove it uses the tested image?

Evidence: the checklist in `archive/older-chapters/10-capstone.md`, with command output or observable URLs.

## Grading

- 90-100%: all capstone criteria, evidence, trade-off explanations, rollback, and incident drill.
- 75-89%: complete pipeline with one weak operational area and no unsafe secret handling.
- 60-74%: local container and CI path works, but cloud or observability evidence is incomplete.
- Below 60%: revisit the failed chapter project before cloud apply.
