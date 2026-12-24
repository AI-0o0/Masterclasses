# Chapter 9: Deploying into Constrained Environments

## Title and Overview

**Will the application start without internet access?**

A program that starts on your laptop may depend on a package you installed months ago. A customer machine with no network access cannot fetch a missing package.

- **Try this:** List the runtime and files the program needs. Check the package in an empty directory and prepare a way back to the old version.
- **What success looks like:** You can distinguish a verified file transfer from a working installation.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Create and inspect an offline deployment bundle with hashes and a manifest.
- Separate environment configuration and secrets from an application artifact.
- Describe proxy, firewall, private registry, TLS, and air-gap constraints without bypassing controls.
- Define health, verification, rollback, and change-window evidence.
- Plan optional Docker/Azure validation safely in a disposable environment.

## Concept 1: Discover the environment before packaging

### Mental model

Start with the computer that will run the program. Ask about its operating system, processor, installed software, disk space and network access. Who can copy files there, change settings and restore an earlier release? Check those answers before packing the files.

**Diagram: Deployment discovery identifies gates before an artifact moves.**

```mermaid
flowchart LR
    A[Application artifact] --> I[Environment inventory]
    I --> D[Dependencies and trust]
    I --> N[Network and identity]
    I --> O[Operations and rollback]
    D --> G[Approval gate]
    N --> G
    O --> G
    G --> P[Deploy or hold]
```

#### Monday at the customer — fictional composite

Ledgerly asks for a deployment to a private subnet with no outbound access.

- **Tempting wrong move:** download packages during installation.
- **Better move:** confirm the supported runtime, prepare a reviewed folder of install packages or a self-contained application elsewhere, transfer it through the approved path, and check file hashes before installation. A customer-approved private registry may offer another approved way to transfer packages.

### Tradeoffs

| Approach | Choose it when | Cost if wrong |
|---|---|---|
| Offline package folder | The runtime allows package installation | A package built for a different system may not install |
| Container image | Container runtime and image transfer are approved | Runtime, image scanning, and registry requirements add gates |
| Private registry | Customer operates an approved internal registry | Requires identity, network, and registry ownership |
| Source deployment | Build tools and source review are approved in target | Reproducibility and dependency drift risks increase |

### Failure walkthrough

- **What you notice:** installation fails in the restricted environment.
- **What to check:** package resolver attempts an external connection or a wheel has the wrong platform tag.
- **Possible cause:** target inventory was assumed rather than measured.
- **How to recover:** stop installation, preserve the artifact and error, rebuild against the confirmed target, and request the approved transfer route.
- **How to prevent a repeat:** test from a clean offline destination and retain manifest/hashes. If the runtime cannot be supported, document the blocker and propose an approved alternative.

> **Common misconceptions:** “The customer has cloud” does not mean this machine can reach the internet. A container still needs approved network access, identity, updates and a tested recovery plan.

**Runnable lab:** `labs/ch09-deployment/` checks that each file listed in the manifest exists and matches its recorded hash. The test copies the listed document to a clean folder and detects changes to it. It does not find extra files missing from the list, install an application or prove who approved the manifest.

<details><summary>Interview questions and model answers — environment discovery</summary>

1. **What do you ask before an air-gapped deployment?** Runtime/platform, dependency source, transfer approval, trust certificates, service identity, storage, health checks, logs, change window, and rollback.
2. **Why verify hashes?** To see whether the file matches an independently trusted manifest. A matching hash alone cannot tell you who created either file.
3. **What if a required dependency is absent offline?** Hold deployment, identify an approved source or compatible implementation, and never bypass the customer's network controls.

</details>

## Concept 2: Package configuration, secrets, and dependencies safely

### Mental model

**Think about this:** Which settings can travel with the package, and which must the operator supply on site?

Package the program separately from settings that change on each computer. Keep passwords and keys in the approved secret service. A *manifest* is a list of expected files and checks, such as file hashes. Check that list against a trusted copy. Test all required settings before the program changes anything important.

**Diagram: The same reviewed artifact receives approved environment configuration.**

```text
Reviewed artifact + dependency manifest + hashes
                         |
              approved environment configuration
                         |
             secret reference, never secret value
                         |
                    validated startup
```

#### Monday at the customer — fictional composite

An operator proposes putting the API token in a `.env` file beside the bundle. Use a secret reference or customer-approved runtime injection, restrict file permissions, and ensure diagnostics redact values. A managed secret store or workload identity can improve the design when the customer provides it.

### Tradeoffs

| Configuration method | Choose it when | Cost if wrong |
|---|---|---|
| Environment variables | Simple approved runtime injection is available | Process dumps and careless diagnostics may expose values |
| Mounted config file | Structured non-secret settings need review | File permissions and rotation require ownership |
| Secret manager reference | Customer identity and service are available | Adds dependency and access setup |

### Failure walkthrough

- **What you notice:** a support archive contains a production token.
- **What to check:** archive includes raw environment/config output.
- **Possible cause:** support collection was not allowlisted.
- **How to recover:** revoke/rotate through the approved process, restrict the archive, notify the security owner, and remove it according to policy.
- **How to prevent a repeat:** redact by default and test support bundles with synthetic secrets. If the customer requires a field, document its purpose and retention.

> **Common misconceptions:** A secret in a private repository is still a secret exposure. Configuration validation should not print the invalid value.

**Runnable lab:** the bundle checker rejects a manifest containing a secret-like filename or missing hash.

<details><summary>Interview questions and model answers — packaging</summary>

1. **What belongs in an offline bundle?** Reviewed application bytes, approved dependencies, manifest, hashes, version, install/verify instructions, and reset/rollback notes.
2. **What should never be bundled?** Credentials, private keys, unreviewed customer data, or environment-specific secrets.
3. **How do you prove the deployed artifact is the reviewed one?** Compare manifest and SHA-256 hashes at transfer, install, and post-deploy verification.

</details>

## Concept 3: Deploy, verify, and roll back through customer controls

### Mental model

**Think about this:** Can the previous version still read the data after the upgrade?

Copying files is not the end of a deployment. Follow the customer’s change window. Have the owner check that the program starts and completes one known task. Agree what failure means “stop and restore the old version.” Practise restoring it. Writing “we can roll back” is not the same as testing it.

**Diagram: Deployment has a reversible gate.**

```mermaid
flowchart TD
    B[Bundle verified] --> C[Approved change window]
    C --> I[Install or start]
    I --> H[Health and smoke checks]
    H -->|Pass| A[Owner accepts evidence]
    H -->|Fail| R[Stop and rollback]
    R --> V[Verify prior state]
```

#### Monday at the customer — fictional composite

A new build starts, but its health endpoint is green while the first business request fails. Do not call the deployment successful. Stop new traffic if authorized, preserve diagnostics, run the rollback trigger, and verify the prior version. A corrected dependency or configuration evidence can support a new window.

### Tradeoffs

| Rollout | Choose it when | Cost if wrong |
|---|---|---|
| In-place | Small service and tested rollback | Failure can affect all users at once |
| Blue/green | Two environments and traffic switch are available | Extra capacity and routing complexity |
| Small staged rollout | The change can first go to a small group and the team can measure its effect | Weak monitoring may miss harm before expansion |

### Failure walkthrough

- **What you notice:** rollback restores the process but leaves incompatible data or configuration.
- **What to check:** rollback was never rehearsed against the release.
- **Possible cause:** rollback was treated as “install the old binary.”
- **How to recover:** follow the approved recovery procedure and involve the data owner before any corrective write.
- **How to prevent a repeat:** test artifact, config, schema, traffic, and data recovery together. If rollback cannot restore the prior state, hold release until a recovery design is approved.

> **Common misconceptions:** A health check is one signal. A rollback command is not rollback evidence.

**Checkable artifact:** `solutions/ch09/deployment-plan.md` contains preflight, verification, rollback trigger, owner, and change-window fields.

<details><summary>Interview questions and model answers — deployment operations</summary>

1. **What is the rollback trigger?** A pre-agreed observable failure condition, owner, and time/action boundary.
2. **How do you verify an offline deployment?** Check artifact hashes, dependency/runtime versions, startup/config validation, health, representative smoke behavior, logs, and owner acceptance.
3. **What should happen if approval is delayed?** Keep the prior approved state, continue safe preparation, and do not treat silence as authorization.

</details>

## Mid-chapter Exercises

### Exercise 1: Build an environment inventory

**Medium.** Complete an inventory for a private subnet with no outbound internet and a customer-managed registry. Include evidence and owner for each unknown. [Model answer](../../solutions/ch09/exercise-inventory.md).

### Exercise 2: Review a rollback plan

**Hard.** Identify the missing rollback evidence in a plan that only says “redeploy the previous image.” [Model answer](../../solutions/ch09/exercise-rollback.md).

## Chapter Project: Offline deployment bundle

### Overview and learning goals

Create a deterministic bundle manifest and deployment plan for a small local service, without connecting to a customer or cloud environment.

### Customer context

The fictional Ledgerly target has no outbound internet, an approved transfer process, and a customer operator who must accept verification. Docker/Azure are optional extensions and are not required for the core project.

### Functional requirements

1. Build a bundle manifest with artifact version, files, hashes, dependency/runtime assumptions, and forbidden contents.
2. Define preflight, install, health/smoke verification, owner acceptance, stop condition, and rollback.
3. Separate non-secret configuration from secret references.
4. State the evidence required before a new deployment window.

### Non-functional requirements

Offline and deterministic; no credentials or customer data; reproducible hashes; explicit security, operability, and rollback boundaries.

### Deliverables and exact file tree

```text
bundle-manifest.json
deployment-plan.md
```

### Acceptance criteria

```bash
python labs/ch09-deployment/check.py solutions/ch09/bundle-manifest.json
python -m unittest discover -s labs/ch09-deployment/tests -v
```

### Reference solution

See `solutions/ch09/`.

## Recap

- Inventory the target before choosing packaging.
- Keep artifacts portable and secrets out of bundles.
- Verify hashes and runtime assumptions offline.
- Define deployment acceptance and rollback before the change window.
- Use Azure or Docker only through a disposable, approved environment.

## Self-check Quiz

1. Does a private subnet guarantee package availability?
2. What proves the transferred artifact matches the reviewed build?
3. Where should secrets live?
4. What makes rollback real?
5. Can a green health endpoint alone accept a deployment?

<details><summary>Show quiz answers</summary>

1. No; outbound access, registry access, or an offline dependency bundle must be confirmed.
2. Manifest and hash comparison at transfer/install plus recorded verification.
3. In an approved runtime injection or secret mechanism, referenced without printing the value.
4. A tested procedure covering artifact, configuration, data/schema, traffic, and state verification.
5. No; representative behavior and owner-accepted evidence are also needed.

</details>

## Further reading

- [Optional local/Azure verification](../../VERIFY_LOCALLY.md).
- [Course sources](../../SOURCES.md).
