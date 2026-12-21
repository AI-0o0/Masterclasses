# Shipping quote learner project

Implement the package and CLI described in Chapter 07. Use integer cents and whole grams. Local costs 200 cents plus 25 cents per started 100-gram unit; express costs 500 cents plus 40 cents per started 100-gram unit.

~~~bash
go test ./...
go run ./cmd/shipquote -service local -grams 800
~~~

Expected success output: quote_cents=400. Add tests for invalid weight, unknown service, rounding, and the exported API from an external test package.
