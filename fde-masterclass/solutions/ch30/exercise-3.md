# Reporting API contract — decision for the dispatch controller

**What happened:** A client renders an unavailable batch as zero.

A dated report gives dispatch a fallback. Label its age so nobody reads yesterday’s count as today’s result.

**What to do:** Use an explicit conflict response and retain the last good report with an age label.

**Reconsider when** the client distinguishes unavailable from zero. Until then the risk is false operational alerts.
