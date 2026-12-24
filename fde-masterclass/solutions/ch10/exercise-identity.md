# Exercise answer: workload identity

Ask the customer which service-identity mechanism is supported and approved. A dedicated workload identity should have only read access to the required endpoint, an owner, expiry/rotation or certificate renewal path, auditability, and revocation. Do not reuse a human SSO session. On rejection, pause the scheduled import and retain the last verified checkpoint; do not fall back to a broader credential.
