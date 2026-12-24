# Exercise answer: three health claims

- **Liveness:** the process responds to a local health request. An operator can restart the process if unresponsive.
- **Dependency:** the configured API is reachable and responds to a non-sensitive health check. A red signal routes to the service/access owner; it does not include credentials.
- **Batch completion:** all pages validated and the terminal marker was reached for the recorded run. An incomplete signal means preserve the checkpoint and inspect/restart under the retry policy.

None of these signals proves record correctness or business acceptance; those need separate validation evidence.
