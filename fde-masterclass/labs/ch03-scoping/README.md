# Chapter 3 lab: scoping and estimation packet

## Learning goal

Validate that a planning packet makes scope, acceptance, uncertainty, estimate limits, and the first safe delivery gate explicit.

This checker is structural. It cannot decide whether a real customer agrees with the scope, whether an estimate is accurate, or whether a proposed metric is useful.

## Setup and safety

Run from the course root with Python 3. The reference packet uses fictional Ledgerly content and local files only. Do not add credentials, production data, network calls, or write actions to the packet.

## Run the checker

```bash
python labs/ch03-scoping/check.py solutions/ch03/project
```

Expected result:

```text
Scoping packet check passed: goals, criteria, owners, assumptions, estimate, and decision gate present
```

## Run the tests

```bash
python -m unittest discover -s labs/ch03-scoping/tests -v
```

The tests cover the reference packet and reject a goal whose acceptance owner is blank. They do not grade writing quality or customer judgment.
