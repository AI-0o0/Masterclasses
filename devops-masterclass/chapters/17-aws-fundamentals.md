# Chapter 17 - Cloud and AWS fundamentals, IAM, billing alarms

## Objectives and prerequisites

Explain regions, availability zones, IAM, roles, policies, accounts, and billing alarms. Prerequisite: Chapters 0-16. A cloud provider rents computing services; a region is a geographic area; an availability zone is an isolated location within a region. IAM is identity and access management.

## Problem, analogy, concept, internals

Cloud convenience can hide authorization and cost. Analogy: AWS is a city of rented utilities; IAM is the badge office and billing alarm is the meter warning. AWS evaluates a principal, action, resource, and conditions against policies, then services perform the request.

```mermaid
flowchart LR
  User --> Role[IAM role]
  Role --> Policy[least privilege policy]
  Policy --> Service[AWS service]
  Service --> Billing[usage meter]
  Billing --> Alarm[budget notification]
```

Use roles and short-lived federation; avoid root credentials and long-lived access keys. Trade-off: safer rotation and audit versus setup complexity. AWS resources can cost money; set a budget alert before creating them.

## Worked example

```bash
aws sts get-caller-identity
aws configure list
```

Expected: identity ARN/account and configured sources. These commands were not run here because AWS CLI and credentials are unavailable.

### Task 17.1 (10 minutes): least privilege

Write the minimum actions needed for CI to push ECR and deploy ECS. Success: wildcard resource access is challenged.

<details><summary>Solution</summary>Scope ECR push actions to one repository and ECS update/describe actions to one cluster/service; use OIDC conditions for repository and environment.</details>

### Task 17.2 (15 minutes): billing alarm

Create a budget plan without applying resources. Success: notification recipient and monthly threshold are named.

<details><summary>Solution</summary>Use AWS Budgets, set a low threshold, enable forecast and actual notifications, and remember it is a notification rather than a spending cap.</details>

### Task 17.3 (10 minutes): account safety

List root-account protections. Success: MFA, no routine root keys, and contact information are included.

<details><summary>Solution</summary>Enable MFA, remove root access keys, use an admin role for administration, and keep billing contacts current.</details>

## Break it and fix it

Use an intentionally missing permission in a disposable policy simulation, inspect AccessDenied, then identify principal/action/resource before changing policy.

## Common mistakes, cheat sheet, interview

Do not hard-code keys, use root daily, or assume free tier means free. Region is geography; AZ is failure domain; role is assumable identity; policy is permission document; budget alerts notify. IAM denial is usually a missing allow or explicit deny.

## Project

Create an AWS account safety checklist, OIDC trust design, budget alert plan, and cost inventory for the capstone.

Verification: no key in Git; all roles have scope; budget notification is documented; teardown is explicit.
