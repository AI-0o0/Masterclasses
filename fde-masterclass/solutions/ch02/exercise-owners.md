# Exercise model answer: identify missing decision owners

**Known from the scenario:** finance director sponsors and sets priority; reconciliation analyst performs the reported workflow; billing system analyst owns billing amount/status fields; IT/security analyst describes access controls; a finance reviewer is referenced as approving adjustments.

**Unresolved:** who defines valid-match policy; who owns the processor export and its correction/completeness semantics; who accepts the first-slice evidence; who operates and supports any future service. The transcript does not prove that the sponsor can decide these matters.

Four neutral questions:

1. “Who is accountable for defining which payment states and evidence count as a valid match, and how is that rule documented today?”
2. “Who owns the processor export and can explain its batch, correction, duplicate, and late-arrival behavior?”
3. “Who will review sample results and decide whether the evidence is sufficient for acceptance?”
4. “If a future service has a missing file or failed run, which role responds, and who is the backup?”

While roles are identified, the FDE can refine the reported workflow, prepare field questions, run deterministic local tests on synthetic fixtures, and draft a read-only report design. Do not request live access, write to financial records, or claim the proposed match rule has been accepted.
