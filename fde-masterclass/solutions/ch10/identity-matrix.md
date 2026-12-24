# Identity matrix — fictional Ledgerly

| Subject | Purpose | Mechanism to confirm | Scope/owner | End condition |
|---|---|---|---|---|
| Human reviewer | Inspect proposed exceptions | Customer SSO implementation (SAML/OIDC details to confirm) | Named person; finance application role | Project/window end or customer revocation |
| Workload | Read approved payment records | Customer-approved OAuth client credentials, managed identity, API key, or mTLS pattern; exact choice unconfirmed | Dedicated service identity; read-only endpoint | Disable workload or revoke credential |

Authentication confirms the subject; resource authorization must separately grant the required read action. This matrix does not imply that any access has been approved.
