# Approval, audit and interruption — decision for the finance controller

**What happened:** The operator loses confirmation during a review.

If the evidence changed, show the new difference and ask for fresh approval. Replaying a saved decision should never create another entry.

**What to do:** Inspect the durable key and revalidate evidence before a retry.

**Reconsider when** the audit store confirms a missing effect. Until then the risk is repeated actions.
