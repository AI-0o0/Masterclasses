# Exercise answer: missing-value semantics

| Input | Interpretation | Safe handling until contract is confirmed |
|---|---|---|
| `0` amount | Numeric zero, if valid for the currency/field | Preserve as zero; do not conflate with missing |
| Blank settlement time | Unknown or absent time | Keep null/unknown; do not substitute midnight or current time |
| `N/A` amount | Sentinel or invalid text | Preserve raw text and quarantine/flag; do not coerce to zero |
| Column absent | Schema change or unsupported version | Hold the batch and ask the source owner; do not fill a guessed default |

Owner-approved semantics can change a disposition; the raw representation and decision evidence remain recorded.
