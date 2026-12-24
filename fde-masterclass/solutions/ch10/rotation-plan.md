# Credential lifecycle — fictional service identity

1. Credential owner records scope, expiry, consumer, and approved store.
2. Request new credential through the customer process; do not place the value in source or chat.
3. Inject it through the approved runtime mechanism and validate a read-only health/contract call with redacted output.
4. If validation fails, stop requests and keep the old credential only if the provider and customer explicitly permit overlap; otherwise hold the job and ask the owner.
5. After the customer owner confirms the consumer uses the new credential, revoke the old one and record the audit result.
6. On suspected exposure, notify the credential/security owner immediately and follow their revoke/incident process; do not wait for scheduled rotation.
