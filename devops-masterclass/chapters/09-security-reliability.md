# Chapter 9 — Security, reliability, and incident response

## Learning objectives and prerequisites

Apply least privilege, threat-model the API, define reliability targets, and execute an incident response loop. Prerequisite: Chapters 0–8.

## Problem first

Availability without security is not production readiness, and security controls that nobody can operate fail during an incident. **Least privilege** grants only the access needed. **Reliability** is consistent service behavior over time. An **incident** is an event that materially harms users or operations.

## Concepts and patterns

Use short-lived GitHub OIDC credentials for AWS instead of static keys; restrict the trust policy to repository and branch/environment. Set workflow `permissions` to read by default. Use private database networking, TLS, image scanning, dependency updates, non-root containers, and secret rotation.

**SLO** (service-level objective) is a target such as 99.5% successful requests over 30 days. **Error budget** is the allowed failure implied by that target. Use SLOs for release decisions; avoid false precision before measuring a baseline. Trade-off: explicit risk decisions, with monitoring and alert quality required.

```mermaid
flowchart LR
  Detect --> Triage --> Mitigate --> Verify --> Communicate --> Learn
  Learn --> Action[corrective action]
```

### Task 9.1 (15 minutes): threat model

List assets, entry points, threats, and controls for Notes API. Success check: include database credentials, public API, and a denial-of-service threat.

<details><summary>Solution</summary>Assets: notes and database credentials. Entry points: HTTPS API and CI. Threats: credential leak, injection, unauthorized access, denial of service. Controls: secret manager, parameterized SQL, authentication/authorization, rate limiting, TLS, least-privilege IAM, scanning, and alerts.</details>

### Task 9.2 (15 minutes): incident drill

Simulate `/health` returning 503 and write the first five operator actions. Success check: mitigation happens before deep root-cause work.

<details><summary>Solution</summary>Acknowledge alert; declare severity and owner; check dashboard/logs; stop or roll back the latest change; verify health and communicate status. Then preserve evidence and investigate database cause.</details>

## Worked example: short postmortem

```markdown
# 2026-12-23 database outage
Impact: 18 minutes of failed note writes; reads were degraded.
Detection: NotesApiHigh5xx alert at 14:02 UTC.
Timeline: 14:02 alert; 14:05 rollback; 14:10 database connection limit found; 14:20 mitigation verified.
Root cause: connection pool setting exceeded the small database limit.
What helped: health check, immutable digest, rollback runbook.
Actions: cap pool size, add connection saturation dashboard, rehearse restore. Owner/date: assigned in tracker.
```

Expected output is blameless, time-stamped, impact-focused, and contains owners for actions. This is an example, not a real incident.

## Common mistakes and debugging

- Searching for blame: focus on system conditions and controls.
- Rotating a secret without finding consumers: inventory clients and verify after rotation.
- Alerting on CPU only: include user-facing success and latency signals.
- No restore test: a backup is not evidence until restore succeeds.

## Project

Create a threat model, SLO/error-budget statement, incident runbook, and a simulated incident postmortem.

Verification: no static cloud key exists; runbook has commands and rollback; postmortem has impact, timeline, cause, and owned actions; restore procedure is described.

## References

[AWS Well-Architected security pillar](https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/welcome.html), [GitHub OIDC](https://docs.github.com/en/actions/concepts/security/openid-connect), [SRE workbook](https://sre.google/workbook/).
