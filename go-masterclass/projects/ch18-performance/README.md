# Chapter 18 — Performance starter

Study the reference and reproduce the measurement process yourself. Keep the simple and optimized implementations, establish a benchmark baseline, profile, document evidence, then make one measured improvement.

Measured on Linux/amd64, Intel Core i3-10110U, Go 1.23.12, 10,000 rows and 1,000 accounts: linear 43.8–46.0 ms/op, 89.8 KB/op, 11 allocs/op; map 2.16–3.03 ms/op, about 243 KB/op, 29 allocs/op. Synthetic results describe this machine and fixture, not a portable guarantee.
