# Exercise answer: unsafe retry policy

Infinite retry can amplify a downstream failure and hide a permanent input problem. Advancing the watermark before writing can skip records after a crash. Classify errors, bound attempts and total deadline, preserve the last durable checkpoint, stage/validate input, apply repeat-safe writes, verify destination controls, and commit the checkpoint last. On failure, expose run state and owner escalation; do not advance progress until recovery evidence passes.
