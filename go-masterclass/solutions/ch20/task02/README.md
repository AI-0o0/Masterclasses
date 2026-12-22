# Task 2 reference — Balanced postings

The minimal posting example is [`examples/02-ledger/main.go`](../examples/02-ledger/main.go). The capstone repository persists a debit and credit in one PostgreSQL transaction and the integration test verifies their totals after concurrent transfers.
