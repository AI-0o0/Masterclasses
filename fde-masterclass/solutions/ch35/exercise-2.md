# Case decomposition and system design — decision for the interview panel

**What happened:** A dispatcher asks for live data but the upstream export closes only at shift end.

Ask what the dispatcher decides, how old the data may be and when the source updates. Faster polling cannot make an unpublished record appear.

**What to do:** Offer a validated close report and explicitly label data age.

**Reconsider when** the upstream owner exposes an authorized earlier signal. Until then the risk is an expensive design with unchanged freshness.
