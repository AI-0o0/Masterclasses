# Exercise answer: encoding change

1. Stop the affected ingestion and preserve the exact input bytes, filename, receipt time, and previous parser version.
2. Compare byte sequences for the affected name and other known fields; do not use replacement-character decoding as evidence.
3. Ask the producer owner for the declared encoding and whether the change was intentional; record the answer and sample source evidence.
4. Test the approved strict decoder on a disposable copy and compare identifiers, names, record counts, and round-trip behavior.
5. Add a regression fixture and deploy through the normal review/change gate. Reprocess only with an approved idempotent correction plan and retain lineage to the original.
