# Task 1 reference — Money invariants

The runnable arithmetic example is [`examples/01-money/main.go`](../examples/01-money/main.go). The Ledgerly domain package in [`capstone/ledgerly/internal/domain/money.go`](../../../capstone/ledgerly/internal/domain/money.go) adds currency validation, checked subtraction, and transfer-amount validation. Run `go test ./internal/domain` from the capstone module to exercise the boundary cases.
