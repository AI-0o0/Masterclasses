# PII, output filtering and audit — decision for the privacy lead

**What happened:** A debug trace contains a synthetic contact field.

Allow only `status` with a value of `open` or `held`. The lab checks the supplied fields. Reviewing stored logs is a separate task.

**What to do:** Restrict the trace, involve privacy staff and rebuild logging from permitted fields.

**Reconsider when** a sanitized replay covers logs and exports. Until then the risk is a second copy of sensitive data.
