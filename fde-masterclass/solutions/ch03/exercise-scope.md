# Exercise model answer: bound the request

## Evidence status

- **Stated request:** “Automate every match before quarter close.”
- **Reported workflow:** an analyst compares two exports and queues exceptions.
- **Unknown:** approved data path, match-rule owner, representative population, correction behavior, and authorized acceptance owner.

## Problem statement

The analyst spends effort comparing billing and processor exports, while exceptions need a reliable review path. The present evidence is a reported workflow, not direct observation; the operational impact and exact success definition remain unmeasured.

## Goals

1. On generated synthetic examples, produce a read-only candidate/exception report with source-row references and reason labels; acceptance is a passing fixture test plus a recorded review by a designated finance reviewer.
2. Identify the missing source, rule, and access decisions required before any customer-specific pilot; acceptance is an owner-assigned decision log with evidence and due triggers.

## Non-goals

- No automatic posting, payment release, or customer-record mutation.
- No production access or customer data movement.
- No claim that every match is found or that time is saved.
- No scheduled or unattended operation.

## Expansion gate

Expand only after the customer names the source owner, business-rule owner, acceptance reviewer, and security approver; approves the sample/data path; and agrees on representative examples and measurable criteria. Until then, continue only with generated synthetic fixtures and clearly labeled proposals.
