# Offline bundle and manifest — decision for the change manager

**What happened:** The application starts on staging but requires a missing dependency inside the zone.

Get the approved file list through a trusted channel independent of the copy you are checking. A matching file and list alone do not prove approval.

**What to do:** Rebuild in a clean directory and inventory every dependency.

**Reconsider when** a disconnected install and rollback both succeed. Until then the risk is a failed change window.
