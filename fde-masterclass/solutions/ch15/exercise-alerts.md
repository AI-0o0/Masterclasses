# Exercise answer: failure and silence alerts

- **Missing source file:** severity based on customer-approved freshness impact; show expected marker/window and last arrival; route first to the source owner to confirm schedule exception or delivery failure. Mark downstream data stale.
- **Failed load:** include run ID, task, input range, error class, and last committed checkpoint; route to pipeline operator. Stop at the retry budget, preserve evidence, and resume only from validated state.

The two conditions are separate: the missing-file alert may occur without a task run or task failure.
