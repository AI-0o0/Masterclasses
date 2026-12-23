# Task: graceful worker shutdown

Track jobs in flight, stop pulling new jobs after SIGTERM, wait to a deadline, and report the jobs that must be retried. State which resources close after the drain completes.

Difficulty: Medium.
