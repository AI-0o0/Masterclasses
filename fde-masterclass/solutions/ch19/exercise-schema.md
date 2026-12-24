# Exercise answer: strict summary schema

Allow only a top-level `items` array. Each item has exactly an evidence ID, an approved reason enum, and a bounded confidence category; reject unknown fields/types. After schema validation, check every evidence ID against the caller-authorized set and confirm that the source supports the reason. Unknown IDs or unsupported reasons are rejected and surfaced for review; do not invent replacements. Schema changes require versioning and regression tests.
