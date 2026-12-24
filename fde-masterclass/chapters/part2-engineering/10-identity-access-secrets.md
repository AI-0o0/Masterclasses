# Chapter 10: Identity, Access and Secrets

## Title and Overview

**What access does one investigation require?**

Signing in tells a service who you are. A separate decision determines which records you can read or change. These steps are called authentication and authorization.

- **Try this:** Ask for the smallest permission that lets you investigate, name the approver and agree when access ends.
- **What success looks like:** You can explain how to withdraw access and how to keep secrets out of support notes.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Request access by naming purpose, resource, actions, scope, duration, owner, and revocation.
- Distinguish a human identity from a service identity and authentication from authorization.
- Explain the roles of SSO, SAML, OIDC, OAuth client credentials, API keys, and mTLS at a practical level.
- Keep credentials out of code, logs, artifacts, and support bundles.
- Plan expiry, rotation, revocation, and recovery without bypassing customer controls.

## Concept 1: Request least privilege through the customer's process

### Mental model

Write an access request as a sentence: “This support engineer needs to read this batch until Friday to explain a missing payment.” Name the approver, how the work will be recorded and who will remove access. This is least privilege: give only the access the job requires.

**Diagram 10.1 — A request becomes access only after the customer's owner approves it.**

```mermaid
flowchart LR
    P[Purpose and resource] --> R[Least-privilege request]
    R --> O[Customer owner review]
    O -->|Approved| G[Grant with expiry]
    O -->|Denied or delayed| S[Safe synthetic work]
    G --> U[Use and audit]
    U --> X[Expire or revoke]
```

#### Monday at the customer — fictional composite

Ledgerly asks the FDE to troubleshoot one failed import. A broad database admin grant would be quicker. Request read-only access to the specific schema and a limited time window, with a named owner and approved connection method. A narrower sanitized export may remove the need for direct access entirely.

### Tradeoffs

| Access method | Choose it when | Cost if wrong |
|---|---|---|
| Sanitized artifact | A narrow question can be answered without interactive access | Sanitization may remove needed context |
| Temporary human access | Interactive diagnosis is necessary and customer policy permits it | Session and data exposure require supervision and expiry |
| Service identity | A deployed workload needs repeatable machine access | Long-lived or overbroad identity is difficult to govern |

### Failure walkthrough

- **What you notice:** the FDE cannot access a resource and uses a teammate's token.
- **What to check:** audit identity does not match the approved request.
- **Possible cause:** delivery pressure overrode identity accountability.
- **How to recover:** stop use, notify the access owner, revoke/rotate affected credentials as directed, and resume through the approved route.
- **How to prevent a repeat:** define backup owner and escalation path before the window. If access is denied, continue only with approved synthetic data or request an approved artifact.

> **Common misconceptions**
>
> - Being authenticated proves identity; it does not prove permission for the requested action.
> - An emergency need does not make a shared account acceptable.
> - Least privilege includes time and environment, not only role names.

**Checkable artifact:** `solutions/ch10/access-request.md` contains a scoped request and rejection fallback.

<details><summary>Interview questions and model answers — access requests</summary>

1. **What makes an access request reviewable?** Purpose, exact resource/actions, environment, duration, identity, approver, audit evidence, and revocation plan.
2. **What do you do when access is denied?** Confirm the reason and authorized alternatives, continue safe work, and adjust scope or request a sanctioned artifact.
3. **Why avoid shared credentials?** They weaken attribution, revocation, and incident investigation and often exceed the user's needed scope.

</details>

### Exercise 1: Narrow the request

Rewrite “give me access to the database” for a read-only invoice discrepancy investigation. Include expiry and revocation. **Medium.** [Model answer](../../solutions/ch10/exercise-request.md).

## Concept 2: Choose identity and credential mechanisms deliberately

### Mental model

**Think about this:** Is a person signing in, or does a scheduled job need to identify itself?

Single sign-on (SSO) lets a person use the organization’s sign-in service. SAML and OpenID Connect (OIDC) are standards that pass sign-in information to an application.

OAuth client credentials let a program identify itself to another service. This flow is for programs that can protect their credentials. It does not identify the person using the program. An API key is a secret that whoever has it can present. Mutual TLS (mTLS) uses certificates to check both ends of a connection. Check the service instructions and customer rules before choosing a method.

**Diagram 10.2 — Human sign-in and workload authorization have different subjects.**

```mermaid
flowchart LR
    H[Human] --> S[Customer SSO: SAML or OIDC]
    S --> A[Application session]
    W[Workload identity] --> T[OAuth client credentials or mTLS]
    T --> R[Resource authorization]
```

#### Monday at the customer — fictional composite

Ledgerly uses SSO for people and asks about a scheduled integration. Copying an engineer's session token into the job would confuse human and workload identity. Ask for the customer's approved service identity pattern with its own scope and owner. If the job is only a one-time local demonstration, no customer identity is needed.

### Tradeoffs

| Mechanism | Choose it when | Cost if wrong |
|---|---|---|
| Human SSO session | Interactive user workflow | Human session lifetime and claims may not suit a background job |
| OAuth client credentials | Workload needs token-based API access | Secret or key rotation and scope must be operated |
| mTLS | Customer requires certificate-based peer authentication | Certificate issuance, trust, expiry, and renewal add operations |
| API key | Provider-supported bounded integration and customer approves | Bearer leakage and coarse scope can create broad exposure |

### Failure walkthrough

- **What you notice:** an integration stops after credential expiry.
- **What to check:** authentication errors coincide with expiry/rotation events.
- **Possible cause:** no owner or renewal alert.
- **How to recover:** pause requests, route renewal through the approved owner, validate the new credential without printing it, then resume within a bounded window.
- **How to prevent a repeat:** inventory expiry, rotation, overlap, and revocation. If the provider cannot safely overlap credentials, schedule a coordinated change with a rollback path.

> **Common misconceptions**
>
> - OAuth is an authorization framework; the chosen flow and identity provider determine the actual behavior.
> - SSO does not automatically authorize every application action.
> - mTLS certificate presence alone does not establish application-level permission.

**Checkable artifact:** the access matrix in `solutions/ch10/identity-matrix.md` separates human and workload identities.

<details><summary>Interview questions and model answers — identity protocols</summary>

1. **What is the difference between SAML and OIDC?** Both can support federated human sign-in, but use different protocol/token models; verify the customer's implementation and claims rather than assuming equivalence.
2. **Why is a user's token a poor background credential?** It binds automation to a human session and its lifecycle, weakens attribution, and may grant inappropriate scope.
3. **What does mTLS add?** Certificate-based peer authentication at the transport layer; application authorization remains a separate decision.

</details>

### Exercise 2: Select a workload identity

Choose an identity approach for a scheduled read-only import and list lifecycle owners and failure behavior. Do not assume a specific provider. **Hard.** [Model answer](../../solutions/ch10/exercise-identity.md).

## Concept 3: Store, rotate, revoke, and prove secret hygiene

### Mental model

**Think about this:** After replacing a credential, how will you confirm the job uses the new one and the old one no longer works?

Give the program its secret when it starts, through the approved secret service. Record who owns it and what it can access. Never put it in a log or package. To replace it, create the new secret, confirm the program works, switch over and remove the old one. If it may have leaked, remove it promptly and follow the incident process.

**Diagram 10.3 — Rotation and revocation are planned lifecycle paths.**

```text
Issue -> inject by approved mechanism -> use and audit -> rotate/validate -> revoke old
  |                                                                    |
  +-------------------- exposure suspected -> contain/revoke ----------+
```

#### Monday at the customer — fictional composite

A developer pastes a token into a bug report. Deleting the visible line may not remove copies or history. Stop sharing, notify the credential owner, and follow the customer's rotation/revocation and incident process. Evidence that the token is synthetic and never accepted by a live service changes severity, but it should still be removed from future artifacts.

### Tradeoffs

| Method | Choose it when | Cost if wrong |
|---|---|---|
| Runtime secret manager | Approved identity and store are available | Startup depends on store availability and policy |
| Protected file injection | Customer supports controlled file permissions and rotation | Copies/backups can persist longer than intended |
| Environment injection | Simple runtime supports it and process exposure is understood | Dumps and diagnostics may reveal values |

### Failure walkthrough

- **What you notice:** a credential appears in logs.
- **What to check:** secret scan or owner report.
- **Possible cause:** raw configuration logging or exception interpolation.
- **How to recover:** restrict access to the log, notify the security owner, rotate/revoke as directed, and preserve sanitized evidence.
- **How to prevent a repeat:** allowlist diagnostic fields and test with synthetic canary secrets. If exposure scope is unknown, treat it as exposed until the authorized owner determines otherwise.

> **Common misconceptions**
>
> - Removing a secret from the current file does not revoke it.
> - Secret rotation should be tested before the emergency.
> - A synthetic secret is still inappropriate in a real credential-shaped artifact.

**Runnable lab:** the offline checker looks for required words and credential-like strings in the sample packet. It does not test an identity provider, detect every possible secret, or prove that a real access request is safe.

<details><summary>Interview questions and model answers — secret lifecycle</summary>

1. **What is your first step after a token is exposed?** Stop further disclosure, notify the authorized security/credential owner, and follow revocation/rotation instructions; do not decide exposure scope alone.
2. **How do you test redaction?** Use a known synthetic canary secret and assert it is absent from logs and support output.
3. **What should a rotation plan include?** Owner, expiry, issuance, validation, consumer switch, overlap rules, rollback, old-key revocation, and audit evidence.

</details>

### Exercise 3: Plan a credential rotation

Write a rotation sequence for a fictional service identity, including a failure path if the new credential fails validation. **Medium.** [Model answer](../../solutions/ch10/exercise-rotation.md).

## Mid-chapter Exercises

### Exercise 4: Respond to an access blocker

The customer approval queue misses the requested test window. Draft an update that preserves the boundary, provides safe work, and asks for a decision. **Medium.** [Model answer](../../solutions/ch10/exercise-blocker.md).

## Chapter Project: Access and secret lifecycle packet

### Overview and learning goals

Prepare an access request, identity matrix, and rotation plan for the fictional Ledgerly read-only integration without using real credentials.

### Customer context

The service may later read an approved payment endpoint. Customer IdP, token mechanism, approver, network path, and rotation rules are unknown. Use placeholders and synthetic examples only.

### Functional requirements

1. Request exact resource/action/environment/duration and identify approver and revoker.
2. Separate human reviewer identity from workload identity.
3. State storage, expiry, rotation, revocation, audit, and redaction behavior.
4. Define a safe fallback while approval or rotation is blocked.

### Non-functional requirements

Least privilege, no shared account, no secret values, documented ownership, explicit failure/expiry response, and customer approval before access.

### Deliverables and exact file tree

```text
access-request.md
identity-matrix.md
rotation-plan.md
```

### Acceptance criteria

```bash
python labs/ch10-identity/check.py solutions/ch10
python -m unittest discover -s labs/ch10-identity/tests -v
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Scope | Broad/unclear access | Some limits | Exact resource/action/time scope | Evidence, owner, and revocation path explicit |
| Identity | Human/workload conflated | Difference stated | Separate identities and owners | Protocol choice tied to customer constraints |
| Lifecycle | No expiry/rotation | Some lifecycle steps | Rotation and revoke path | Failure recovery and audit evidence rehearsed |

### Self-review checklist

- Does the role expire, and who can revoke it?
- What happens at 3 a.m. if the credential is rejected?
- Can access be lost without exposing a fallback credential?
- Who owns a production secret and its rotation evidence?

### Stretch goals

1. Add a synthetic secret-scanning test over the packet and sample logs.
2. Draw a trust-boundary diagram for human and workload identities.

### Reference solution

See `solutions/ch10/`.

## Recap

- Request access through the customer's process with a bounded purpose and duration.
- Keep human sessions separate from workload identities.
- Treat protocol names as a starting point; verify the implementation and claims.
- Plan expiry, rotation, revocation, redaction, and ownership together.
- Continue safe synthetic work when approval is pending.

## Self-check Quiz

1. Does successful authentication grant permission to every API action?
2. Why is a human SSO token unsuitable for scheduled work?
3. What does mTLS authenticate, and what remains separate?
4. What should happen when a token is suspected to be exposed?
5. What details make a least-privilege request actionable?

<details><summary>Show quiz answers</summary>

1. No; authorization determines permitted actions and scope.
2. It couples automation to a person's session and lifecycle and can misattribute activity.
3. It authenticates a transport peer; application permissions remain separate.
4. Contain disclosure, notify the authorized owner, follow revoke/rotate procedures, and preserve sanitized evidence.
5. Identity, purpose, resource, action, environment, duration, approver, audit, and revocation owner.

</details>

## Further reading

- [Course sources and protocol references](../../SOURCES.md).
- [Verification safety guidance](../../VERIFY_LOCALLY.md).
