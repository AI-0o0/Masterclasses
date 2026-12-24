# Exercise answer: plan review

The documented index `idx_payment_invoice` is available for a predicate on `payment_record(invoice_no)`. `EXPLAIN QUERY PLAN` can show an indexed search for that lookup in the generated SQLite database. A broad aggregate may still scan the table because it needs many rows. The plan is evidence of the chosen access path for this small fixture; it is neither a runtime benchmark nor evidence about PostgreSQL or a production-sized database.
