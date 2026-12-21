# JSON and CSV reporter reference

The command validates a strict CSV header, parses RFC3339 timestamps and integer cents, calculates checked totals, and writes stable JSON or an embedded-template text report.

~~~bash
go test ./...
go vet ./...
go run ./cmd/reporter -input report/testdata/input.csv -format text
go run ./cmd/reporter -input report/testdata/input.csv -format json
~~~

Text output is:

~~~text
Transactions: 3
Total cents: 1975
auth: 500
ledger: 1475
~~~

The JSON output contains rows 3, total_cents 1975, and by_service values auth 500 and ledger 1475. Amounts remain integer cents.
