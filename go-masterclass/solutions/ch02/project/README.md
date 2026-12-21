# Configurable Pricing Calculator reference

This reference uses integer cents. Unit price is limited to 10,000,000 cents, quantity to 1,000 per line, and line count to 100. The largest subtotal is 1,000,000,000,000 cents, and the basis-point multiplication stays within int64.

~~~bash
go run . -discount-threshold 10000 -discount-bps 500 coffee:1299:3
go run . -discount-threshold 3000 -discount-bps 500 coffee:1299:3
go test ./...
~~~

The second command prints subtotal 3897, discount 194, and total 3703 cents. Integer division truncates fractional cents; a production product must define its rounding policy.
