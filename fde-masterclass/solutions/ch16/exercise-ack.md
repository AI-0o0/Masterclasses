# Exercise answer: business rejection after transport receipt

Transport receipt means the file reached the transport layer only. The business acknowledgment's transaction-specific rejection means records remain unaccepted until the source/partner contract says otherwise. Match the acknowledgment to the envelope/control IDs, inventory rejected records and reasons, reconcile accepted/rejected counts and totals, and ask the partner owner to approve correction. Replay only rejected records if the contract permits and idempotency is established; never resend the whole file blindly.
