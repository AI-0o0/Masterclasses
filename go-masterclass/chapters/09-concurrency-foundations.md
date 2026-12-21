# Chapter 09 — Concurrency Foundations

## Title and overview

Concurrency lets a program make progress on independent work without waiting for each operation to finish in sequence. Go provides goroutines, channels, and synchronization primitives, but a goroutine is not free and shared memory is not automatically safe. The key engineering work is deciding who owns data, how work stops, and what synchronization establishes a safe handoff. This chapter covers goroutines, channels, select, WaitGroup, locks, Once, atomics, the memory model, leaks, and the race detector.

## Learning objectives

After this chapter you can:

- Start goroutines with clear ownership and a way to wait for completion.
- Use buffered and unbuffered channels, directional channel types, and select.
- Coordinate completion with WaitGroup and protect shared state with Mutex.
- Choose Once or atomic for narrow synchronization needs.
- Identify goroutine leaks and close channels from the sending side that owns them.
- Explain happens-before in practical terms and use the race detector.
- Build a bounded concurrent URL checker with deterministic result ordering.

## Concepts

### 1. Goroutines, WaitGroup, and ownership

A goroutine is a function executing concurrently with its caller. Go schedules goroutines onto operating-system threads. Starting one is cheap compared with a thread, but it still consumes stack, scheduler, and application resources. Every goroutine should have a clear exit condition, and the component that starts work should normally own how it is joined or canceled.

~~~go
package main

import (
	"fmt"
	"sort"
	"sync"
)

func main() {
	shipments := []string{"SHP-18", "SHP-12", "SHP-31"}
	results := make(chan string, len(shipments))
	var workers sync.WaitGroup
	for _, reference := range shipments {
		workers.Add(1)
		go func(reference string) {
			defer workers.Done()
			results <- "checked " + reference
		}(reference)
	}
	workers.Wait()
	close(results)
	var checked []string
	for result := range results {
		checked = append(checked, result)
	}
	sort.Strings(checked)
	fmt.Println(checked)
}
~~~

Expected output:

~~~text
[checked SHP-12 checked SHP-18 checked SHP-31]
~~~

The channel is buffered to the number of jobs, so workers can finish their send even before main begins receiving. WaitGroup tracks completion; it does not protect shared data. The loop variable is passed as an explicit function argument, which is clear across Go versions. With a go 1.22 or newer language version, range variables declared by the loop are per-iteration; modules declaring older semantics keep the prior behavior. Passing the value explicitly remains readable and safe.

> **Non-idiomatic:** Start goroutines and assume they finish before the process exits.
>
> **Idiomatic:** Make the lifecycle explicit with a WaitGroup, channel protocol, or context-aware group, then wait at the owning boundary.

> **Why Go does it this way:** Goroutines make concurrency syntax lightweight, while synchronization stays explicit in the program structure.

> **Common mistakes:** Calling WaitGroup.Add after starting the goroutine; copying a WaitGroup after use; sharing a slice or map without synchronization; launching work with no cancellation or join path.

> **Idiomatic way:** Call Add before launch, defer Done inside the worker, and choose one clear owner for shared state and shutdown.

#### Mid-chapter task 1 — Parallel shipment checks

**Description:** Check a batch of shipment references concurrently and keep output stable.

**Requirements:** Use a fixed worker count and WaitGroup. Collect each result with its input index and return results in original order. Do not have workers append to a shared slice without a lock.

**Example input/output:** Input [SHP-7, SHP-2] returns checked results in that same order even if the second finishes first.

**Hint:** Write indexed results into distinct slice slots or send indexed result values to one collector.

**Difficulty:** Medium.

**Reference:** [Task 1 solution](../solutions/ch09/task01/README.md).

### 2. Channels, directions, and select

An unbuffered channel synchronizes sender and receiver: the send waits until a receiver is ready. A buffered channel can hold a limited number of values before senders block. The buffer is part of the protocol, not a general performance fix. A receive-only channel can be returned to consumers, while a send-only channel can be passed to producers.

~~~go
package main

import "fmt"

func shipmentEvents() <-chan string {
	events := make(chan string, 2)
	events <- "packed"
	events <- "dispatched"
	close(events)
	return events
}

func main() {
	for event := range shipmentEvents() {
		fmt.Println(event)
	}
}
~~~

Expected output:

~~~text
packed
dispatched
~~~

The producer creates and closes the channel because it knows no more values will be sent. Consumers should not close channels they do not own. Sending to a closed channel panics; receiving from a closed channel returns queued values and then the zero value with ok=false.

~~~go
package main

import (
	"fmt"
	"time"
)

func main() {
	ready := make(chan string, 1)
	go func() { time.Sleep(20 * time.Millisecond); ready <- "inventory response" }()
	select {
	case response := <-ready:
		fmt.Println(response)
	case <-time.After(time.Second):
		fmt.Println("inventory timed out")
	}
}
~~~

Expected output:

~~~text
inventory response
~~~

select chooses a communication that can proceed. If several cases are ready, one is selected pseudo-randomly. A time.After timeout is easy for a one-off example; repeated hot loops should use a reusable timer to avoid unnecessary allocations. If no case can proceed and there is no default, select blocks.

> **Tip:** Prefer context cancellation for operation lifetimes. A timeout case inside select is useful for a small local choice, but context carries a cancellation signal across API boundaries.

> **Common mistakes:** Waiting forever on a channel no sender will close; using default to turn a blocking protocol into a busy loop; closing a channel from a receiver while a sender may still send.

> **Idiomatic way:** Specify which goroutine owns each send and close, and ensure every blocking send or receive has a counterpart or cancellation case.

#### Mid-chapter task 2 — Make a channel pipeline stoppable

**Description:** Convert an order event producer into a consumer that can stop on context cancellation.

**Requirements:** Accept context.Context, return a receive-only output channel, stop sending when context is canceled, and ensure no producer goroutine remains blocked after the consumer stops. The producer is responsible for closing its output channel.

**Example input/output:** Cancel after reading one event; the producer returns and its completion signal closes.

**Hint:** Use select around both input receives and output sends.

**Difficulty:** Hard.

**Reference:** [Task 2 solution](../solutions/ch09/task02/README.md).

### 3. Mutex, Once, atomic, and the memory model

A mutex protects a critical section that reads or writes shared state. RWMutex can permit multiple readers, but it adds complexity and is not automatically faster. A WaitGroup coordinates completion; it does not make concurrent writes safe. sync.Once runs initialization once even when multiple goroutines call it. Atomic operations are appropriate for simple independent counters or flags, not for multi-field invariants.

~~~go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	var balanceCents int64
	var workers sync.WaitGroup
	for index := 0; index < 100; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			mu.Lock()
			balanceCents += 25
			mu.Unlock()
		}()
	}
	workers.Wait()
	fmt.Println(balanceCents)
}
~~~

Expected output:

~~~text
2500
~~~

Without the mutex, multiple goroutines can read the same old balance and overwrite each other's update. This is a data race as well as a lost-update bug. The lock establishes mutual exclusion around the read-modify-write operation.

~~~go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var initialized sync.Once
	var processed atomic.Int64
	var workers sync.WaitGroup
	for index := 0; index < 100; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			initialized.Do(func() { fmt.Println("consumer ready") })
			processed.Add(1)
		}()
	}
	workers.Wait()
	fmt.Println("processed:", processed.Load())
}
~~~

Expected output:

~~~text
consumer ready
processed: 100
~~~

Once guarantees the callback runs once; the callback should not be used for retryable initialization because a panic still counts as the Once call completing. Atomic.Int64 is a typed atomic counter available in modern Go. Atomic operations do not make a compound state transition atomic.

The Go memory model describes when one goroutine's writes become visible to another. Mutex unlock synchronizes before a later successful lock. A channel send synchronizes with the corresponding receive. WaitGroup completion observed by Wait establishes that the registered tasks have finished. If there is no synchronization edge, do not assume another goroutine will see a write promptly or consistently.

> **Warning:** A race-free program can still have a logical concurrency bug such as double-processing a request. The race detector finds unsynchronized memory access, not every incorrect interleaving.

> **Idiomatic way:** Protect related state with one clear mutex or ownership protocol. Use atomics for independent scalar state only when the invariants are obvious.

### 4. Goroutine leaks and the race detector

A goroutine leak occurs when a goroutine can no longer make progress but remains alive. Common causes include an unbuffered send after the only receiver exits, waiting for a channel nobody closes, ignoring context cancellation, and creating unbounded workers. Leaked goroutines retain stacks and referenced objects and may hold resources.

~~~go
package main

import (
	"context"
	"fmt"
	"time"
)

func pollInventory(ctx context.Context, finished chan<- struct{}) {
	defer close(finished)
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
			fmt.Println("inventory checked")
			return
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go pollInventory(ctx, finished)
	cancel()
	<-finished
	fmt.Println("worker stopped")
}
~~~

Expected output:

~~~text
worker stopped
~~~

Cancellation may happen before the worker prints, so the only stable output is worker stopped. A goroutine that can block must have a defined cancellation or completion path. The race detector instruments memory access and reports races in executed paths; run meaningful tests under go test -race ./.... It cannot prove unexecuted paths are race-free.

> **Common mistakes:** Treating successful compilation as proof of race safety; using sleeps in tests to guess that a goroutine has completed; checking only one hot path under -race.

> **Idiomatic way:** Add explicit completion signals, write deterministic tests, and exercise concurrent paths under the race detector.

## Chapter project — Bounded URL checker

### Overview and learning goals

Build a CLI and package that checks a list of URLs with a fixed worker pool. The project reinforces goroutine ownership, channel closure, worker limits, cancellation-aware requests, deterministic result order, and local HTTP testing.

### Functional requirements

1. Accept one or more HTTP or HTTPS URLs as command arguments.
2. Reject a worker count less than one.
3. Use no more than the configured number of concurrent HTTP requests.
4. Return one result per input URL, in input order, with status code or request error.
5. Respect context cancellation and give each request a configured client timeout.
6. Print URL and status in the CLI; print request errors to stderr and return non-zero if any check failed.
7. Do not contact external services in unit tests.

### Non-functional requirements

- Use a WaitGroup and bounded worker count; do not launch one goroutine per URL.
- Close channels from their producer/owner and avoid blocked sends after cancellation.
- Add tests for empty input, invalid workers, HTTP success, HTTP error status, cancellation, and maximum concurrency.
- Run the project under the race detector.

### File structure

~~~text
ch09-urlcheck/
├── go.mod
├── README.md
├── cmd/
│   └── urlcheck/
│       └── main.go
└── checker/
    ├── checker.go
    └── checker_test.go
~~~

### File-by-file description

- go.mod declares example.com/masterclass/urlcheck and Go 1.23. It must not introduce an unnecessary concurrency dependency.
- README.md documents CLI usage, worker limits, cancellation, and test commands. It must not claim the tool proves a URL is safe or permanently available.
- cmd/urlcheck/main.go parses worker count and URLs, creates a timeout-bound client and signal-aware context, formats results, and chooses the process exit code. It must not implement the worker pool.
- checker/checker.go declares Result, ErrInvalidWorkerCount, and Check. It must preserve result order and not mutate caller input.
- checker/checker_test.go uses httptest servers to cover status, errors, cancellation, and maximum active handlers. It must not use public URLs or timing sleeps as the only synchronization assertion.

### Step-by-step build guide

1. Define Result with URL, status code, and error fields, plus a typed invalid-worker error.
2. Validate worker count and handle empty input before creating goroutines.
3. Create a jobs channel and results channel sized for the URL count; enqueue indexed jobs and close the jobs channel from the caller that owns it.
4. Start exactly workers worker goroutines. Each worker builds a request with the provided context, calls the provided client, and sends one indexed result.
5. Use a WaitGroup and one closer goroutine to close results after every worker exits.
6. Collect into a result slice by index so completion order cannot change output order.
7. Write an httptest handler that counts simultaneous requests and verify the active count never exceeds worker count.
8. Add a signal-aware CLI context and run all checks, including -race.

### Acceptance criteria

- go test ./..., go vet ./..., and go test -race ./... pass.
- A local fixture returning 204 is reported as status 204.
- A non-2xx status is reported accurately; transport failure is returned as an error.
- The test's observed active-handler maximum is at most the configured worker count and greater than one when sufficient URLs are provided.
- Canceling the parent context causes in-flight requests to stop and all worker goroutines to finish.
- CLI output order matches argument order.

### Stretch goals

- Add a per-host concurrency limit.
- Add a token-bucket request rate limiter.
- Export Prometheus counters using bounded labels such as status class, not full URL.

**Reference solution:** [Bounded URL checker reference](../solutions/ch09/project/README.md).

## Recap

- Goroutines need an explicit owner and exit path.
- WaitGroup waits for completion but does not protect shared state.
- Channel capacity is a protocol decision; it does not replace a receiver.
- The sender owns closing a channel.
- select provides cancellation and timeout alternatives for channel operations.
- Mutex protects compound state; Once and atomics solve narrower problems.
- Synchronization establishes happens-before visibility guarantees.
- -race detects executed data races but does not prove all concurrency logic correct.

## Self-check quiz

1. Does WaitGroup make concurrent writes to one slice safe?
2. Who should normally close a channel?
3. What does a mutex add to a shared read-modify-write?
4. Can atomic operations alone enforce a multi-field invariant?
5. What does the race detector fail to guarantee?

<details>
<summary>Answers</summary>

1. No. It only waits for registered work to complete.
2. The producer that owns sending and knows no more values will be sent.
3. Mutual exclusion and a synchronization edge between unlock and a later lock.
4. No. Use a mutex or a different atomic state design for compound invariants.
5. It cannot prove unexecuted code is race-free or detect every logical concurrency bug.

</details>

## Further reading

- [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
- [Share Memory By Communicating](https://go.dev/doc/effective_go#sharing)
- [The Go Memory Model](https://go.dev/ref/mem)
- [Race detector](https://go.dev/doc/articles/race_detector)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)
- [sync package](https://pkg.go.dev/sync)
- [sync/atomic package](https://pkg.go.dev/sync/atomic)

