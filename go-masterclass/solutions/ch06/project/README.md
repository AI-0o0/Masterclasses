# File-Based Expense Tracker reference

The tracker stores category, integer amount cents, and description in CSV. A missing file is treated as an empty store; adding creates it, while list/total report no expenses or zero cents. Amounts are currency-neutral and never pass through floating point.

~~~bash
go run . add expenses.csv travel 2500 train
go run . list expenses.csv
go run . total expenses.csv
go test ./...
~~~

CSV quoting is handled by encoding/csv, so descriptions may contain commas when supplied as a single shell argument. Errors are wrapped at parser/storage/command boundaries and displayed once by main.
