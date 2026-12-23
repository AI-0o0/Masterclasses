# Chapter 6 — Infrastructure as code with Terraform

## Learning objectives and prerequisites

Read a Terraform graph, pin providers, plan safely, and describe a cheap AWS ECS deployment. Prerequisite: Chapters 0–5. AWS account and credentials are required only for the optional lab.

## Problem first

Clicking a console creates undocumented, hard-to-repeat infrastructure. **Terraform** is a declarative IaC tool: configuration states what resources should exist; `plan` previews changes and `apply` requests them. **State** records resource identity and must be protected.

```mermaid
flowchart LR
  HCL[.tf files] --> Init --> Plan --> Review --> Apply
  Apply --> AWS[(AWS resources)]
  State[(remote state)] <--> Apply
```

Pin the Terraform CLI and provider. Use remote encrypted state with locking for a team; a local state file is acceptable only for a disposable experiment and must not be committed. Trade-off: remote state adds setup and prevents collisions.

## Worked example

Create `infra/main.tf`:

```hcl
terraform {
  required_version = "= 1.11.4"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "= 5.83.0"
    }
  }
}

provider "aws" { region = var.aws_region }

variable "aws_region" {
  type    = string
  default = "us-east-1"
}

resource "aws_ecr_repository" "notes" {
  name                 = "notes-api"
  image_tag_mutability = "IMMUTABLE"
  image_scanning_configuration { scan_on_push = true }
}

output "repository_url" { value = aws_ecr_repository.notes.repository_url }
```

Run `terraform init`, `terraform fmt -check`, and `terraform validate`. Expected: providers initialize; formatting and validation exit 0. `terraform plan` is the point at which the ECR repository change is previewed. `apply` is billable only when resources or storage incur charges; inspect the plan first. This was not run because Terraform is not installed.

### Task 6.1 (15 minutes): graph the dependency

Explain why the output cannot be known before the repository exists. Success check: you mention an implicit resource reference.

<details><summary>Solution</summary>The output references `aws_ecr_repository.notes.repository_url`, so Terraform creates the repository before evaluating the output. Terraform builds a dependency graph from references.</details>

### Task 6.2 (15 minutes): plan discipline

Write the safe command order for a pull request. Success check: no `apply` occurs before review.

<details><summary>Solution</summary>`terraform fmt -check`, `terraform init -backend=false`, `terraform validate`, `terraform plan -out=tfplan`; upload the plan for review; apply only the reviewed plan in a protected environment.</details>

## Pattern: Terraform versus GitOps

Use Terraform for cloud infrastructure boundaries and long-lived resources; use a GitOps reconciler for application desired state when that platform exists. Avoid two tools managing the same resource. Trade-off: clear ownership reduces drift, but requires a documented boundary.

## Common mistakes and debugging

- Provider upgrades surprise you: commit `.terraform.lock.hcl` and review upgrades.
- State is lost: configure remote state and backups before shared use.
- Plan wants to replace a resource: inspect changed immutable attributes and state before approval.
- Credentials in files: use AWS role/profile or OIDC; never hard-code keys.

## Project

Create an `infra/` directory with pinned Terraform and provider versions, format/validate CI, and an explicit destroy section.

Verification: `terraform validate` passes in an installed environment; plan is reviewed; no secret appears in `.tf`; `terraform destroy` is documented.

## References

[Terraform language](https://developer.hashicorp.com/terraform/language), [AWS provider](https://registry.terraform.io/providers/hashicorp/aws/latest), [ECR](https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html).
