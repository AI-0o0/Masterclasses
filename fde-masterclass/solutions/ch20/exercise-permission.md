# Exercise answer: permission-aware retrieval

Resolve caller identity and permitted document scope in the application before candidate text is assembled into context. Retrieve only authorized versions, then apply freshness and quality filters, optional ranking, and citation validation. If no permitted fresh evidence remains, abstain with a safe message and route the source gap to the owner. Do not retrieve broadly and ask a model to hide disallowed results.
