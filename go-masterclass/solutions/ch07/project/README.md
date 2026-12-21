# Shipping quote reference

The reference has a reusable shipping package and a thin CLI. Prices are integer cents. Local costs 200 cents plus 25 cents per started 100-gram unit; express costs 500 plus 40 cents per started unit.

~~~bash
go test ./...
go vet ./...
go run ./cmd/shipquote -service local -grams 800
~~~

The CLI prints quote_cents=400. The domain package returns errors and never prints. The external-package test verifies that the intended API is usable without depending on private fields.
