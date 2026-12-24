# Exercise answer: narrow tool capability

Replace `search_anything(query)` with `lookup_invoice(invoice_id)` that accepts one validated non-empty ID and returns only approved status/amount fields for the caller's authorized scope, with a strict result limit. The application validates identity and permission before lookup and validates result scope afterward. Return safe categories for invalid argument, denied, missing, and unavailable; audit request ID, authorized resource ID, outcome, and tool version. No write, wildcard, arbitrary SQL, or credential-return operation is exposed.
