# Task 2 reference: Tiered discount closure

Validate a nonnegative threshold and a rate from 0 through 10,000 basis points in the constructor. Return a closure that yields zero below the threshold and otherwise computes subtotal * rate / 10,000. Restrict the subtotal or check multiplication before doing it. The project implementation is in ../project/pricing/quote.go.
