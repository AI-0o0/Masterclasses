# Delta Haul — simulation decision record, 2026-12-23

Accountable: dispatch controller. Request: Give us one shipment count. Scope: Report delivered loads once despite conflicting identifiers and repeated scans.

### Three dirty sources

A space-padded load appears twice after joining scans. Use stable event identity and the agreed load grain. Normalize documented whitespace and case before grouping by load. Reopen when a source owner demonstrates case-sensitive identifiers.

### Identity conflicts and unknowns

A depot reuses an alias after a route change. Require unique identity for each counted load. Hold the batch and request an effective-dated crosswalk. Reopen when the depot validates a non-overlapping mapping window.

### Reporting API contract

A client renders an unavailable batch as zero. Preserve a clearly dated fallback while owners resolve conflicts. Use an explicit conflict response and retain the last good report with an age label. Reopen when the client distinguishes unavailable from zero.
