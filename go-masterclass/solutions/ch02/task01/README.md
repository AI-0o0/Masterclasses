# Task 1 reference: Parse a quote request

Implement parseQuoteInput by parsing quantity as int and unit cents as int64. Wrap parse failures with the field name, then enforce the ranges in the chapter. Return zero values when validation fails.

A reference implementation follows the same standard-library-only pattern as pricing.ParseLine in ../project/pricing/quote.go. Run go test ./... from the project module to verify parser behavior.
