# Glossary

This glossary grows as chapters introduce terms. Definitions are practical course definitions, not vendor-specific promises.

- **Abstention:** Withholding an answer when evidence, permission or confidence is insufficient.
- **CAB:** Change advisory board; a group that reviews proposed changes and their operational risks.
- **Crosswalk:** Reviewed mapping between identifiers in different systems.
- **DPA:** Data processing agreement. Ask legal and privacy staff to confirm the appropriate terms.
- **Golden case:** Versioned input with expected properties used to evaluate a change.
- **Rollback:** Returning an application and compatible state to an approved version after a failed change.
- **SLA:** A service level agreement between parties, with terms confirmed by authorized owners.
- **SSO:** Single sign-on, where an identity service authenticates a person for participating applications.

- **Acceptance criterion:** Observable condition that determines whether a deliverable meets an agreed goal.
- **ADR (Architecture Decision Record):** Short record of a significant design choice, alternatives, context, and consequences.
- **Assumption:** Unverified statement used to plan work, with an owner and validation plan.
- **Backfill:** Controlled reprocessing of historical records through a pipeline.
- **Bastion / jump host:** Approved controlled entry point used to reach a restricted network segment.
- **Canonical model:** Stable internal representation used to map multiple source systems consistently.
- **CDC (Change Data Capture):** Technique for identifying and propagating source-record changes.
- **Circuit breaker:** Reliability mechanism that temporarily stops calls to a failing dependency and allows recovery checks.
- **DLQ (Dead-letter queue):** Holding area for messages that cannot be processed normally, preserving them for investigation/replay.
- **FDE (Forward Deployed Engineer):** Engineer working close to customer teams to translate operational needs into deployed technical outcomes and return field learning to product teams.
- **Idempotency:** Property where repeating an operation with the same identity/input does not create unintended extra effects.
- **Lineage:** Traceable record of where data came from and which transformations produced the current value.
- **Minor unit:** Smallest represented currency unit used by an application, such as cents for some currencies; use explicit currency metadata and do not assume all currencies have the same exponent.
- **Non-goal:** Explicitly excluded work that bounds an engagement's commitments.
- **PII:** Personally identifiable information; classify and handle according to customer policy and applicable requirements.
- **RAG (Retrieval-Augmented Generation):** Pattern that retrieves relevant material and supplies it as context to a generative model, typically with source references.
- **SLO (Service Level Objective):** Target for a measured service behavior over a defined window.
- **SOW (Statement of Work):** Written agreement describing scope, deliverables, responsibilities, assumptions, acceptance, and change handling.
- **Watermark:** Stored progress boundary used to identify which source data to process next; design it to handle late-arriving changes.
