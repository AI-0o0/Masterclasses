# Ledgerly reference solution

The complete reference implementation is maintained at [`capstone/ledgerly`](../../../capstone/ledgerly), which is the runnable Chapter 29 solution tree. This solution entry intentionally points to that canonical tree so the learner specification and reference cannot drift.

## Reference tree

```text
capstone/ledgerly/
├── apps/api/{src,test}
├── apps/worker/{src,test}
├── packages/contracts/src
├── packages/domain/src
├── packages/platform/{src,migrations}
└── docs/{openapi.json,architecture.md,threat-model.md,runbook.md,adr}
```

Run the reference with `make -C capstone/ledgerly init`, `make -C capstone/ledgerly build`, and `make -C capstone/ledgerly spec`. Its implementation, tests, migrations, Docker topology, and operational documents are the matching solution for `projects/ch29-ledgerly`.
