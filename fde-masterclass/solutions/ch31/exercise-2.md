# SSO and role mapping — decision for the change manager

**What happened:** A signed-in user lacks the operations group.

Sign-in establishes identity. The queue checks whether that identity belongs to `granite-readers` in the lab.

**What to do:** Deny the operation and route group mapping to the identity team.

**Reconsider when** the identity owner confirms correct membership. Until then the risk is unintended privilege.
