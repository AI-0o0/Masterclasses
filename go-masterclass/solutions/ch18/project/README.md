# Report Service — reference

Run go run ./cmd/report -input testdata/transactions.csv. Expected totals are wallet-a EUR 200 and wallet-b USD 375. Both algorithms use checked integer arithmetic, and tests assert identical sorted output.

Record a baseline with go test -run=^$ -bench=Aggregate -benchmem -count=3 ./internal/report. The fixture has 10,000 rows and 1,000 distinct accounts. Profile the benchmark with -cpuprofile=/tmp/report.cpu and -memprofile=/tmp/report.heap, then inspect with go tool pprof. Enable the optional localhost-only HTTP profiling listener with -pprof for longer-running input; the short sample finishes too quickly for a meaningful HTTP profile.

The map implementation replaces repeated linear searches. It trades more map allocation for lower CPU cost on many distinct keys. Neither algorithm should be chosen from asymptotic complexity alone: measure the actual input distribution.

Measured on Linux/amd64, Intel Core i3-10110U, Go 1.23.12, 10,000 rows and 1,000 accounts: linear 43.8–46.0 ms/op, 89.8 KB/op, 11 allocs/op; map 2.16–3.03 ms/op, about 243 KB/op, 29 allocs/op. Synthetic results describe this machine and fixture, not a portable guarantee.
