# Entity-resolution policy — synthetic exercise only

Use a high-score automatic-match band only after representative labeled evaluation and explicit data-owner approval. Route uncertain pairs to a named data steward for review; keep low-evidence pairs separate. A false merge is treated as higher risk than an unresolved duplicate for this fictional payment workflow because it can assign one party's transactions to another. Finance/data owner accepts the error-cost tradeoff; the team has not approved automatic production merges.

The sample has six labeled pairs and is not production validation. Retain candidate IDs, feature/rule version, score, decision, reviewer/owner, and reason. Re-evaluate after source or mapping changes and sample reviewed cases for label quality.
