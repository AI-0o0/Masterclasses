# Exercise answer: file without completion evidence

Do not publish it as complete. Preserve the immutable source filename/identity and current bytes; ask the producer owner for the completion manifest or an approved atomic-publication signal, then verify digest, row count, and control totals. Keep the run pending and visible with age/owner. If the producer confirms a retry, stage the replacement under a new attempt identity and compare before commit; never merge a partial file silently. Publish only after the agreed completion evidence and validation pass.
