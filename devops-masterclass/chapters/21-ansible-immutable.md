# Chapter 21 - Configuration management with Ansible and immutable infrastructure

## Objectives and prerequisites

Explain Ansible inventories, playbooks, idempotence, and immutable replacement. Prerequisite: Chapters 17-20. Ansible is agentless configuration automation; idempotent means repeated execution converges to the same result.

## Problem, analogy, concept, internals

Hand-configured servers drift. Analogy: Ansible is a checklist read by a remote inspector; immutable infrastructure replaces the whole building from a known plan. Ansible connects over SSH, gathers facts, evaluates tasks, and reports changed/ok/failed.

```mermaid
flowchart LR
  Inventory --> Playbook
  Playbook --> SSH --> Host
  Image[immutable image] --> Replace[replace host]
```

Use Ansible for existing fleets, bootstrap, and OS configuration; use immutable images for repeatable application hosts. Do not use both to fight over the same settings. Trade-off: Ansible fixes in place; immutable replacement improves reproducibility but needs image/build infrastructure.

## Worked example

```yaml
- hosts: api
  become: true
  tasks:
    - name: install curl
      ansible.builtin.package:
        name: curl
        state: present
```

Run `ansible-playbook -i inventory.ini site.yml --check`. Expected: a dry-run summary with changed tasks but no modification. Not run here.

### Task 21.1 (10 minutes): idempotence

Explain `state: present` versus a shell install command. Success: repeated runs are safe.

<details><summary>Solution</summary>The module knows desired package state and reports no change when already present; shell commands may rerun blindly.</details>

### Task 21.2 (15 minutes): secret handling

Choose where an SSH key and database password belong. Success: neither is plaintext in playbook.

<details><summary>Solution</summary>Use protected SSH agent/key files and Ansible Vault or an external secret manager; exclude them from Git.</details>

### Task 21.3 (10 minutes): strategy

Choose Ansible or immutable image for a base OS patch. Success: trade-off is named.

<details><summary>Solution</summary>Use image rebuild/replacement for a stable fleet; use Ansible for urgent controlled remediation, followed by image convergence.</details>

## Break it and fix it

Remove SSH access from inventory, observe connection failure, restore host/user/key settings, and run `--check` first.

## Common mistakes, cheat sheet, interview

Avoid shell-heavy playbooks, secrets in YAML, and unreviewed `become`. Inventory names hosts; playbook declares tasks; module performs idempotent operation; Vault encrypts variables. Immutable infrastructure simplifies rollback by replacing identity.

## Project

Write an Ansible dry-run for a disposable API host and a decision record explaining image rebuild versus in-place configuration.

Verification: check mode works; tasks are idempotent; secrets are protected; ownership boundary is documented.
