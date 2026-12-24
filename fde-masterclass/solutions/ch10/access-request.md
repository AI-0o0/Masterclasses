# Fictional access request — read-only Ledgerly import

**Purpose:** diagnose and validate the synthetic payment import contract. **Resource:** approved payment API endpoint and only required read operation. **Environment:** named test environment; no production access requested. **Identity:** unique named FDE account for interactive review; separate customer-issued workload identity for any scheduled test. **Actions:** read only; no posting, mutation, or admin access. **Duration:** limited to the approved test window with explicit expiry. **Approval:** designated data owner and IT/security approver. **Audit:** customer-approved request and access logs. **Revocation:** customer identity owner disables the grant at expiry or on request.

If denied or delayed, continue only with the generated localhost fixture and request an approved sanitized artifact if needed. No alternate account or route is used.
