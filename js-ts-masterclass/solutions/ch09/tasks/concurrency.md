# Bounded concurrency task

[`boundedLookups`](answers.js) reuses the [indexed worker pool](../project/src/client.js). Each worker claims its index before suspending, checks cancellation, and writes to the original slot. [Tests](answers.test.js) check the active count, order, failure, cancellation and invalid limits.
