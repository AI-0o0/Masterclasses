# Decision log — Ledgerly Freight Finance (fictional)

| Date | Decision / open question | Alternatives | Evidence | Owner | Validation plan | Revisit trigger |
|---|---|---|---|---|---|---|
| 2026-12-23 | Begin with read-only review output | Automatic adjustment; reviewer queue; manual report | A human must approve financial changes; source authority is not yet confirmed | FDE proposes; finance process owner accepts | Trace sample rows to source identifiers and ask reviewer to validate reasons | Revisit only after approval rules and acceptance criteria are documented |
| 2026-12-23 | Do not assume spreadsheet is authoritative | Spreadsheet, billing database, field-by-field ownership | Scenario says both are used; no decision owner has confirmed precedence | Finance process owner and billing data owner | Compare approved synthetic sample; record field-level authority | Revisit after owners sign off on source-to-target mapping |
| 2026-12-23 | Use local synthetic fixtures while access path is unknown | Wait; request broad production credentials; use approved artifacts | Production network and access process are unknown | Customer IT/security owner | Request minimum test access; proceed locally until approved | Revisit when access request is approved or denied |
