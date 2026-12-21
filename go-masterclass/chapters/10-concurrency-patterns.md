# Chapter 10 — Concurrency Patterns

## Title and overview

Concurrency primitives are building blocks. Production programs need repeatable patterns for moving work, bounding resource use, cancellation, and shutdown. This chapter develops pipelines, worker pools, fan-out/fan-in, rate limiting, weighted semaphores, errgroup, retry backoff, and graceful shutdown. It emphasizes that cancellation is a request that must be observed and that every stage must keep making progress or stop.

## Learning objectives

After this chapter you can:

- Propagate cancellation and deadlines through a call tree with context.Context.
- Build pipelines and worker pools that close channels in the correct order.
- Use errgroup to join related tasks and cancel sibling work on failure.
- Bound concurrent and weighted work with a semaphore.
- Rate-limit requests without leaking ticker or timer resources.
- Implement bounded exponential retry that stops when the caller's deadline expires.
- Shut down HTTP servers and background workers gracefully.

## Concepts

### 1. Context cancellation, deadlines, and values

A context carries cancellation, a deadline, and request-scoped metadata across API boundaries. The caller creates or receives it and passes it explicitly as the first parameter. A callee must not store a request context in a long-lived struct or replace a nil context with a background one. Context values are for request-scoped metadata such as a correlation ID, not optional function parameters.

~~~go
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	deadline, ok := ctx.Deadline()
	fmt.Println("deadline configured:", ok && time.Until(deadline) > 0)
}
~~~

Expected output:

~~~text
deadline configured: true
~~~

Always call the cancel function returned by WithCancel, WithDeadline, and WithTimeout, even when work succeeds early. It releases timer and parent-child references. A deadline is a budget shared by downstream work; do not start a fresh full timeout at every layer.

> **Non-idiomatic:** Add context.Context as a field on a long-lived service and reuse it for every request.
>
> **Idiomatic:** Pass the operation's context into each method, for example Transfer(ctx, input).

> **Common mistakes:** Forgetting cancel; using context.Background deep inside a request path; putting business options in context values; treating cancellation as proof that a side effect did not happen.

> **Idiomatic way:** Pass context explicitly, check ctx.Err at safe points, and define what partial results mean when cancellation occurs.

#### Mid-chapter task 1 — Share one request budget

**Description:** Give an order lookup and inventory lookup one overall deadline.

**Requirements:** Accept a parent context, derive a timeout once, pass the derived context to both lookups, and call cancel. If either operation fails, return promptly and preserve the cause.

**Example input/output:** With a 100 ms parent deadline and a 500 ms inventory lookup, the operation returns a deadline error rather than waiting five seconds.

**Hint:** The timeout applies to the whole operation; do not give each lookup its own independent 100 ms budget.

**Difficulty:** Medium.

**Reference:** [Task 1 solution](../solutions/ch10/task01/README.md).

### 2. Worker pools, fan-out/fan-in, and errgroup

A worker pool uses a fixed number of workers to consume jobs. Fan-out distributes work to independent tasks; fan-in collects their results. The key invariants are bounded concurrency, one channel closer per stream, and cancellation on every blocking send and receive. For related goroutines that should share cancellation and return the first error, golang.org/x/sync/errgroup provides a concise group abstraction.

~~~go
package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func main() {
	group, ctx := errgroup.WithContext(context.Background())
	results := make(chan string, 3)
	for _, account := range []string{"acct-19", "acct-23", "acct-31"} {
		account := account
		group.Go(func() error {
			select {
			case results <- "loaded " + account:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}
	if err := group.Wait(); err != nil {
		panic(err)
	}
	close(results)
	for range results { }
	fmt.Println("accounts loaded:", len(results))
}
~~~

Expected output:

~~~text
accounts loaded: 0
~~~

This is an intentionally flawed result count: ranging drains the channel, so len is zero afterward, and output order is irrelevant. Fix the example before using it as a pattern. A correct version must count as it receives. The runnable reference version below keeps the same fan-out structure and demonstrates the corrected count.

> **Warning:** Do not copy a concurrency example whose output is surprising without tracing channel ownership and when values are consumed. Here the workers complete, but the receiver drains before counting.

~~~go
package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func main() {
	group, ctx := errgroup.WithContext(context.Background())
	results := make(chan string, 3)
	for _, account := range []string{"acct-19", "acct-23", "acct-31"} {
		account := account
		group.Go(func() error {
			select {
			case results <- "loaded " + account:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}
	if err := group.Wait(); err != nil {
		panic(err)
	}
	close(results)
	count := 0
	for result := range results {
		fmt.Println(result)
		count++
	}
	fmt.Println("accounts loaded:", count)
}
~~~

Expected output order of the three loaded lines can vary; the final line is always accounts loaded: 3. The explicit loop-variable assignment works across language versions. With a Go 1.23 module, range variables declared in the loop have per-iteration semantics, but keeping the captured value explicit can still make intent clear.

> **Tip:** errgroup is a synchronization and error-propagation tool, not a concurrency limit by itself. Use SetLimit or a semaphore when you need a bound.

> **Common mistakes:** Calling Wait while a result consumer still needs a channel that no goroutine closes; using a buffered channel sized to “usually enough”; returning an error from a sibling after the operation has already committed an external effect.

> **Idiomatic way:** Define which group member owns each channel close and make every send cancellation-aware.

#### Mid-chapter task 2 — Fan out safely

**Description:** Load a set of account summaries concurrently and combine them.

**Requirements:** Use errgroup.WithContext. Limit concurrency to four, stop new work after the first failure, and return a useful error. Results may arrive in any order but the final map must be complete on success.

**Example input/output:** Five account IDs with one simulated failure return an error wrapping the failed account ID; successful input returns five summaries.

**Hint:** errgroup.Group.SetLimit is available in the pinned x/sync version. If tasks send to a channel, account for who closes it and when.

**Difficulty:** Hard.

**Reference:** [Task 2 solution](../solutions/ch10/task02/README.md).

### 3. Semaphores and rate limiting

A semaphore limits simultaneous resource use. Weighted semaphores are useful when jobs consume different amounts of a resource, such as database connections or memory budget. Always release acquired capacity, preferably with defer. A rate limiter controls how frequently work starts; a semaphore controls how much work is in flight. These are different constraints and may both be needed.

~~~go
package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/semaphore"
)

func main() {
	capacity := semaphore.NewWeighted(5)
	ctx := context.Background()
	if err := capacity.Acquire(ctx, 3); err != nil {
		panic(err)
	}
	fmt.Println("reserved units: 3 of 5")
	capacity.Release(3)
	fmt.Println("capacity released")
}
~~~

Expected output:

~~~text
reserved units: 3 of 5
capacity released
~~~

Acquire can wait until capacity is available or the context is canceled. If a request asks for more than the semaphore's total capacity, it can never succeed; validate that before waiting. A semaphore doesn't make data protected by the permit race-free unless the permit protocol also grants exclusive ownership of that data.

A simple rate limiter can use a ticker or a token bucket. A ticker has a fixed interval and can drop ticks when the receiver falls behind. A token bucket allows short bursts while keeping a long-term rate. The x/time/rate package is a common option, but this course keeps the project dependency set narrow and demonstrates a ticker-based limiter.

~~~go
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx := context.Background()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for request := 1; request <= 3; request++ {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fmt.Println("start request", request)
		}
	}
}
~~~

Expected output:

~~~text
start request 1
start request 2
start request 3
~~~

The exact timing is not important, but the order is stable because the loop starts one request per tick. Always stop a ticker when its owner finishes. For a retry loop, use a timer and cap both delay and attempts rather than retrying forever.

> **Common mistakes:** Holding a semaphore permit while waiting for unrelated I/O; forgetting Release on errors; using a ticker as a substitute for a concurrency limit.

> **Idiomatic way:** Acquire immediately before the protected scarce work, release with defer, and make the wait context-aware.

### 4. Pipelines, retries, and graceful shutdown

A pipeline is a sequence of stages connected by channels. Each stage should receive from upstream until it closes, stop on cancellation, close its own output, and avoid retaining unnecessary data. Backpressure occurs when a downstream stage is slower; a bounded channel lets the producer block rather than accumulate unlimited work.

Retries should be selective. Retry transient failures such as some timeouts or throttling responses, but not validation or authorization failures. Use exponential backoff with a maximum delay, a maximum number of attempts, and jitter in production to prevent many clients from retrying in lockstep. Respect the context deadline.

~~~go
package main

import (
	"context"
	"fmt"
	"time"
)

func retry(ctx context.Context, attempts int, operation func() error) error {
	delay := 10 * time.Millisecond
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := operation(); err == nil {
			return nil
		} else if attempt == attempts {
			return err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			if !timer.Stop() { <-timer.C }
			return ctx.Err()
		case <-timer.C:
		}
		if delay < 40*time.Millisecond { delay *= 2 }
	}
	return nil
}

func main() {
	attempts := 0
	err := retry(context.Background(), 3, func() error {
		attempts++
		if attempts < 3 { return fmt.Errorf("temporary inventory failure") }
		return nil
	})
	fmt.Println("attempts:", attempts, "error:", err)
}
~~~

Expected output:

~~~text
attempts: 3 error: <nil>
~~~

When a timer is canceled, stop it and drain its channel when required before reuse. The example creates a new timer each attempt and never reuses it. Production retry code should classify errors and add randomized jitter.

Graceful shutdown means stop accepting new work, signal existing work to finish within a budget, then force-close resources if that budget expires. For net/http, call Server.Shutdown with a deadline. Background workers should receive a cancellation signal and expose a completion path. Do not call os.Exit from a worker goroutine because deferred cleanup in other goroutines will not run.

> **Go Proverb:** Don't communicate by sharing memory; share memory by communicating.

That is a design option, not an absolute ban on mutexes. A mutex is often the clearest tool for small shared state.

#### Mid-chapter task 3 — Retry before the deadline

**Description:** Retry a transient inventory read with bounded exponential backoff.

**Requirements:** Make at most four attempts, double the delay to a documented maximum, stop immediately when context is canceled, and return permanent errors without retrying. Do not use time.Sleep because it cannot be interrupted.

**Example input/output:** Two transient errors then success returns nil after three attempts; cancellation during backoff returns context.Canceled.

**Hint:** Use a timer in a select with ctx.Done and classify retryable errors before scheduling another attempt.

**Difficulty:** Hard.

**Reference:** [Task 3 solution](../solutions/ch10/task03/README.md).

## Chapter project — Streaming log-processing pipeline

### Overview and learning goals

Build a command that reads newline-delimited JSON events, parses them with a bounded worker pool, and aggregates service-level counts. This project reinforces cancellation, fan-out/fan-in, errgroup supervision, backpressure, malformed-record handling, and deterministic aggregation.

### Functional requirements

1. Read newline-delimited JSON records from a file path or standard input.
2. Require timestamp, service, and level fields; count malformed or incomplete records as invalid rather than crashing.
3. Use a configurable, fixed number of parse workers.
4. Aggregate total records, invalid records, and valid record counts by service and level.
5. Stop all pipeline stages when the input read fails or the context is canceled.
6. Emit a stable JSON summary to stdout and diagnostics to stderr.
7. Keep memory bounded by scanner limits, worker count, and channel capacity; do not store all raw records.

### Non-functional requirements

- Use context cancellation and errgroup for stage lifecycle/error propagation.
- Close channels only from the stage that owns sending to them.
- Validate worker count and line-size limits.
- Test with strings.Reader and temporary files; no external service is required.
- Make aggregation deterministic in tests by comparing decoded JSON/maps rather than field order.

### File structure

~~~text
ch10-logpipe/
├── go.mod
├── go.sum
├── README.md
├── cmd/
│   └── logpipe/
│       └── main.go
└── pipeline/
    ├── pipeline.go
    └── pipeline_test.go
~~~

### File-by-file description

- go.mod declares example.com/masterclass/logpipe, Go 1.23, and the pinned x/sync module version. It must not add a second concurrency framework.
- go.sum records verified module checksums and is generated by Go tooling. It must not be edited by hand.
- README.md documents the input schema, CLI behavior, limits, and acceptance commands. It must not imply malformed rows are silently valid.
- cmd/logpipe/main.go parses flags, opens input, creates a signal-aware context, calls pipeline.Process, and writes one summary. It must not implement channel orchestration.
- pipeline/pipeline.go defines Event, Summary, and Process. It must bound channels and workers and not retain the entire input.
- pipeline/pipeline_test.go tests valid and invalid records, worker validation, cancellation, and summary counts. It must not use timing sleeps as synchronization.

### Step-by-step build guide

1. Define Event and Summary with JSON tags and a line limit.
2. Scan input on one goroutine, copy each scanner buffer before reusing it, and send numbered raw lines through a bounded jobs channel.
3. Start the configured parser workers. Each worker decodes one line, validates required fields, and emits a parsed-or-invalid result with context-aware sends.
4. Use a WaitGroup to close the parsed channel after all workers exit; make the producer the owner that closes jobs.
5. Aggregate results in one goroutine or in the Process caller so map writes remain single-owner.
6. Supervise the producer, workers, and closer with errgroup.WithContext; propagate scanner errors.
7. Add tests using strings.Reader, including malformed JSON, an oversized record, and cancellation.
8. Add the CLI and verify compact JSON output and signal-driven cancellation.

### Acceptance criteria

- go test ./..., go vet ./..., and go test -race ./... pass.
- The documented sample yields expected total/invalid/service counts.
- Worker counts below one are rejected.
- Large input does not create a goroutine per record or retain every raw line.
- An upstream read error is returned and all workers exit.

### Stretch goals

- Add a histogram of latency_ms with fixed, documented buckets.
- Add a bounded dead-letter output for invalid records.
- Add a rate-limited live tail mode that polls a file without busy waiting.

**Reference solution:** [Log pipeline reference](../solutions/ch10/project/README.md).

## Recap

- Context is explicit cancellation and deadline state for one operation tree.
- errgroup joins related goroutines and cancels siblings when one returns an error.
- Worker pools bound goroutine count; semaphores bound resource use.
- Rate limits control starts over time; concurrency limits control simultaneous work.
- Pipeline stages need cancellation-aware sends, clear close ownership, and backpressure.
- Retries need error classification, a finite attempt budget, bounded delay, and context checks.
- Graceful shutdown stops new work and gives active work a deadline to finish.

## Self-check quiz

1. Why should every derived context's cancel function be called?
2. Does errgroup.SetLimit cancel work on its own?
3. What is the difference between a semaphore and a rate limiter?
4. Who closes a pipeline stage's output channel?
5. Why should retries add jitter in a distributed service?

<details>
<summary>Answers</summary>

1. To release timer and parent-child resources even when the operation ends early.
2. No. SetLimit bounds active functions; WithContext provides cancellation tied to group errors.
3. A semaphore bounds simultaneous resource use; a rate limiter bounds starts over time.
4. The stage that owns sending to that output and knows no more values will be sent.
5. To avoid synchronized retry bursts from many clients after a shared outage.

</details>

## Further reading

- [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [Package context](https://pkg.go.dev/context)
- [Package errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)
- [Package semaphore](https://pkg.go.dev/golang.org/x/sync/semaphore)
- [Go Memory Model](https://go.dev/ref/mem)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)

