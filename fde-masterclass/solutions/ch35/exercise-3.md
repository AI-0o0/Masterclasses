# API integration coding — decision for the interview panel

**What happened:** A server repeats a cursor after delivering a valid row.

Try a final page, an empty page with a next pointer, a loop, conflicting values for one ID and an unavailable page. Only a complete read earns a count.

**What to do:** Stop at the repeated cursor and keep the old snapshot.

**Reconsider when** a bounded replay reaches a valid terminal page. Until then the risk is silent omissions.
