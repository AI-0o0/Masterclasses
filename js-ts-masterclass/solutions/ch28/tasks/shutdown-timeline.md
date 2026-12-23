# Task: deployment shutdown timeline

Draw the API and worker shutdown sequence from SIGTERM through readiness false, stopping new work, draining in-flight work, closing dependencies, and exit. Compare every timeout with the orchestrator termination grace period.

Difficulty: Hard.
