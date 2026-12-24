# Sources and claim discipline

Use this index to check the course’s technical terms. See the [manual worksheet](CHECK_YOURSELF.md) for claims that need current documents, a real environment or a qualified reviewer.

## FDE role and history

- Chapter 0 describes the role used in these exercises. Employers divide responsibilities differently. Compare the examples with the specific job description you are considering.

## Engineering and integration

Checked 2026-12-24: RFC 9110 §9.2.2 limits automatic retries of non-idempotent operations; RFC 6585 §4 makes `Retry-After` optional for 429. The OpenTelemetry primer describes a span as one operation. Google’s [Handling Overload](https://sre.google/sre-book/handling-overload/) notes that even rejecting a request consumes resources. SQLite’s [SELECT documentation, §2.1](https://www.sqlite.org/lang_select.html) explains how matching row pairs are formed in a join. These statements do not set a provider’s retry policy or predict query speed.

- IETF, [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110), 2022. Supports generic HTTP method, status, and representation terminology in Chapters 6, 11, and 12.
- IETF, [RFC 6585: Additional HTTP Status Codes](https://www.rfc-editor.org/rfc/rfc6585), 2012. Supports discussion of HTTP 429 Too Many Requests in Chapters 6, 11, and 12; it does not prescribe a provider-specific quota policy.
- OpenTelemetry, [Observability primer](https://opentelemetry.io/docs/concepts/observability-primer/), accessed 2026-12-23. Supports the general distinction and use of traces, metrics, and logs in Chapter 11. Verify current documentation for implementation details.
- Google, *Site Reliability Engineering: How Google Runs Production Systems*, Beyer et al., 2016, Chapter 21, “Handling Overload.” Supports general overload and load-shedding concepts in Chapter 11; course examples are not vendor recommendations.
- SQLite, [EXPLAIN QUERY PLAN](https://sqlite.org/eqp.html) and [Transactions](https://www.sqlite.org/lang_transaction.html), accessed 2026-12-24. Confirms that the query-plan command describes an access plan and that SQLite permits only one simultaneous write transaction.
- OpenID Foundation, [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html); IETF, [RFC 6749 §4.4](https://www.rfc-editor.org/rfc/rfc6749#section-4.4) and [RFC 8705](https://www.rfc-editor.org/rfc/rfc8705). Definitions for OpenID Connect, OAuth client credentials and mutual TLS. Integration details still depend on the actual provider.
- Model Context Protocol, [Architecture](https://modelcontextprotocol.io/specification/2025-11-25/architecture), accessed 2026-12-24. Describes MCP’s client-host-server arrangement; it does not provide an assurance that a particular server is trustworthy.
- If a detail is uncertain or implementation-specific, mark it in the [manual check worksheet](CHECK_YOURSELF.md) rather than inventing provider behavior.

## AI / LLM

- Checked 2026-12-24: OWASP’s 2025 LLM application risk list includes prompt injection, sensitive information disclosure, improper output handling, excessive agency, and unbounded consumption. This supports teaching these as risks to consider; it does not show that a specific control prevents them or that every system is vulnerable in the same way. The course’s local stubs do not establish real model capabilities, quality, limits, or pricing.
- OWASP GenAI Security Project, [Top 10 for LLM Applications 2025](https://genai.owasp.org/llm-top-10/), published 2025. Background for Chapters 19–25 on prompt injection, disclosure, output handling, agency, and consumption risks. Recheck the version before relying on this list as current guidance.
- Add exact model/provider documentation when chapter text makes provider-specific claims. Check current provider terms and technical documentation in the approved environment; record the model/version and date in [`CHECK_YOURSELF.md`](CHECK_YOURSELF.md).

## Security and compliance awareness

On 2026-12-24 the AICPA overview, PCI SSC page and EU regulation were accessible. Article 28(3) describes a contract or other binding legal act for processing by a processor. ISO and HHS returned HTTP 403. Confirm editions, coverage and obligations with qualified reviewers. Chapter 26 is an exercise in collecting evidence, not legal advice.

- AICPA & CIMA, [System and Organization Controls: SOC Suite of Services](https://www.aicpa-cima.com/resources/landing/system-and-organization-controls-soc-suite-of-services), SOC reporting context.
- ISO, [ISO/IEC 27001:2022](https://www.iso.org/standard/27001), information security management systems.
- US HHS, [HIPAA for Professionals](https://www.hhs.gov/hipaa/for-professionals/index.html), health information scope questions.
- PCI Security Standards Council, [PCI Data Security Standard](https://www.pcisecuritystandards.org/standards/pci-dss/), payment card data scope.
- European Parliament and Council, [Regulation (EU) 2016/679](https://eur-lex.europa.eu/eli/reg/2016/679/oj), 2016, personal data and processing agreements (Article 28).

## Field labs

FDE Masterclass, *Synthetic world v1 and local decision exercises*, 2026-12-23. [Fixture contract](world/README.md), [deterministic client](world/llm_client.py) and [course plan](COURSE_PLAN.md). Chapters 23–35 teach decisions in fictional composites. Their gates, role names, labels and example outcomes are instructional assumptions. Each chapter links to its reproducible implementation; local simulations provide no production assurance.

## Source review checklist

- [ ] Every externally checkable claim about a real product, standard, regulation, organization, or historical event cites a source listed in this file. If no suitable source is available, mark the claim for manual review in `CHECK_YOURSELF.md`.
- [ ] Source title and responsible organization/author are exact; publication year or access-date convention is recorded.
- [ ] Claims distinguish official/public descriptions from independent analysis.
- [ ] Pricing, performance, and limits are not presented as current unless sourced and dated.
- [ ] Uncertain, current, provider-specific, or customer-specific claims are marked in `CHECK_YOURSELF.md`. Use `VERIFY_LOCALLY.md` for commands that can be run against the local course files.
