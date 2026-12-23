# Chapter 3 - Linux administration: processes, services, packages, disks, SSH

## Objectives and prerequisites

Inspect processes, packages, disks, services, logs, and SSH. Prerequisite: Chapters 0-2. A process is a running program; a service is a managed long-running program; SSH is an encrypted remote-shell protocol.

## The problem and concept

“The server is down” may mean a crashed process, stopped service, full disk, or blocked port. Analogy: a building manager checks occupants, utilities, storage, and access badges separately. The Linux kernel schedules processes; systemd starts units; journald stores service logs; SSH connects a client to `sshd`.

```mermaid
flowchart LR
  SSH[ssh client] --> SSHD[sshd service]
  Systemd --> API[API process]
  API --> Disk[(filesystem)]
  API --> Logs[journal]
```

```bash
ps aux | head
df -h
free -h
systemctl --failed
journalctl -n 20 --no-pager
```

Expected: process rows, filesystem percentages, memory totals, failed units, and recent logs. `head` limits rows; `--no-pager` avoids an interactive viewer.

### Pattern: SSH keys

Use keys with passphrases and controlled agent forwarding; avoid Internet-exposed password login. Trade-off: stronger access and automation, with key lifecycle work.

### Task 3.1 (10 minutes): process lifecycle

Start `sleep 300 &`, find it with `pgrep -af sleep`, and terminate it. Success: no matching process remains.

<details><summary>Solution</summary>`sleep 300 &`; capture the PID from `pgrep -af sleep`; run `kill PID`; confirm with `pgrep -af sleep`.</details>

### Task 3.2 (15 minutes): disk alarm

Print filesystems above 80%. Success: output contains percentage and mount point.

<details><summary>Solution</summary>`df -P | awk 'NR>1 {gsub("%","",$5); if ($5 > 80) print $5 "%", $6}'`.</details>

### Task 3.3 (15 minutes): SSH config

Explain `Host`, `HostName`, `User`, and `IdentityFile`; explain why a private key cannot enter Git. Success: all four are described.

<details><summary>Solution</summary>They define a local alias, destination, remote user, and key path. The private key proves identity and must be protected and ignored by Git.</details>

## Break it and fix it

Run `systemctl status does-not-exist.service`. Distinguish “unit not found” from “failed,” then inspect valid names with `systemctl list-units --type=service`.

## Common mistakes, cheat sheet, interview

Do not kill unknown processes, install random scripts, ignore disks, or copy keys. `ps` processes; `df` disk; `free` memory; `systemctl` services; `journalctl` logs; `ssh` remote shell. A process is running now; a service is an operational definition managed by a supervisor. Diagnose a full disk with `df`, `du`, and retention policy.

## Project

Create a read-only operations checklist for load, memory, disk, failed services, logs, listening ports, and SSH.

Verification: every command is read-only; normal output is recorded; abnormal output has a next diagnostic command.
