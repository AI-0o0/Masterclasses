# Maintenance and upgrades — decision for the duty manager

**What happened:** An old binary starts against a changed schema but reads no jobs.

Step back once the receiving team has named owners, demonstrated recovery and agreed who handles future updates.

**What to do:** Pause the upgrade and restore the compatible snapshot in isolation.

**Reconsider when** a restored sample reconciles to source totals. Until then the risk is silent loss of pending work.
