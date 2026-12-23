# Promise chain task

[`traceRecovery`](answers.js) records the reason in `catch` and returns a plain string. That fulfills the next promise, so `then` adds the fallback to the trace. A successful request skips the rejection handler. See [both assertions](answers.test.js).
