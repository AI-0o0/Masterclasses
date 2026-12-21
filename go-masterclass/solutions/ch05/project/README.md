# Payment-Method Simulator reference

This local simulator demonstrates strategies only. It sends no network requests and does not process real payments. Amounts and fees are integer cents. The card fee is 250 basis points (2.5%) with integer truncation; bank and store credit have no fee.

~~~bash
go run . simulate card 10000
go run . simulate bank 10000
go run . simulate credit 2500
go test ./...
~~~

Example card output: card: amount=10000 cents fee=250 cents total=10250 cents. The Simulator depends on PaymentMethod and returns the concrete Receipt value.
