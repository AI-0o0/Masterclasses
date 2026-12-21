# Streaming log pipeline learner project

Implement the pipeline and CLI from Chapter 10. Use newline-delimited JSON, a fixed parser pool, bounded channels, errgroup cancellation, and a single-owner aggregator. Invalid records count as invalid; line-limit and reader failures return errors. Run go mod tidy to record x/sync checksums.
