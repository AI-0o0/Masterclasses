# Granite Cooperative — simulation decision record, 2026-12-23

Accountable: change manager. Request: Install our pilot in the sealed zone. Scope: Prove offline reproducibility and scoped operator access.

### Offline bundle and manifest

The application starts on staging but requires a missing dependency inside the zone. Verify the manifest through an independently approved channel. Rebuild in a clean directory and inventory every dependency. Reopen when a disconnected install and rollback both succeed.

### SSO and role mapping

A signed-in user lacks the operations group. Separate verified identity from authorization for a specific action. Deny the operation and route group mapping to the identity team. Reopen when the identity owner confirms correct membership.

### Rollback in a restricted window

The new release passes health but cannot read the queue. Obtain local change approval after the service owner verifies function. Restore the previous compatible package and verify a known job. Reopen when the change manager accepts a repeated functional drill.
