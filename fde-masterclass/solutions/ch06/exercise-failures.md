# Exercise answer: classify API failures

| Failure | Action | Safe diagnostic |
|---|---|---|
| 401 | Stop; request approved credential/access correction | `unauthorized` plus request context, no token |
| 503 | Bounded retry within deadline, then stop | `temporary_unavailable`, attempt count |
| Connection refused | Do not loop; verify local service/port and retry only by explicit operator action | `transport_failed` |
| Malformed JSON | Stop the page and keep batch incomplete | `invalid_json`, response size/metadata only if approved |
| Unsupported schema | Stop and request contract review before adapting | `unsupported_contract`, observed version label |
