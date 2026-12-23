# Chapter 18 — Performance and Debugging

## Overview

Performance work starts with a representative workload and a measurement. This chapter teaches benchmarks, profiles, traces, escape analysis, allocation reduction, sync.Pool tradeoffs, and interactive debugging with Delve. The goal is to explain a bottleneck with evidence before changing code.

## Learning Objectives

- Write stable benchmarks that report allocations and compare alternatives.
- Collect CPU, heap, goroutine, and execution trace profiles.
- Read escape-analysis output and identify allocation hot paths.
- Reduce allocations without obscuring ownership or correctness.
- Use sync.Pool only for reusable temporary objects with no semantic lifetime.
- Drive Delve to a breakpoint and inspect program state.

## Concepts

### 1. Benchmark representative work

Benchmarks are tests with a calibrated loop. Keep fixture setup outside the timed region, prevent the compiler from discarding the result, and run enough samples to separate signal from noise. Compare like-for-like code under the same Go version and machine.

~~~go
package main

import "fmt"

func renderAccount(id string, cents int64) string { return fmt.Sprintf("%s:%d.%02d", id, cents/100, cents%100) }
func main() { fmt.Println(renderAccount("account-2048", 123456)) }
~~~
Expected output: account-2048:1234.56.

The project benchmark uses the same loop discipline described above. Run go test -bench=Aggregate -benchmem ./... and compare ns/op, B/op, and allocs/op. A microbenchmark is only useful if that operation matters in the actual request path.

> **Warning:** Benchmarking a different workload from production gives precise numbers for the wrong question.

> **Why Go does it this way:** Explicit values and ordinary functions keep this behavior inspectable with the standard toolchain.

> **Common mistakes:** Ignoring boundary errors and treating local measurements or deployment defaults as production guarantees.

> **Idiomatic way:** Keep the implementation simple, exercise its failure path, and record evidence for the decision.

#### Mid-chapter task 1 — Build a baseline

**Description:** Benchmark parsing and formatting of a ledger amount.

**Requirements:** Use a stable fixture, include ReportAllocs, store the result in a package-level sink, and run 3 samples.

**Example input/output:** The output includes BenchmarkMoneyParse, ns/op, B/op, and allocs/op; the exact values depend on hardware.

**Hint:** Use go test -run=^$ -bench=Money -benchmem -count=3.

**Difficulty:** Easy.

**Reference:** [Task 1](../solutions/ch18/task01/README.md).

### 2. Profiles locate where time and memory go

CPU profiles sample active stacks. Heap profiles show live or allocated memory. Goroutine profiles show blocked stacks and leaks. A trace records scheduling, blocking, syscalls, and GC activity over time. Keep debug endpoints private and profile a representative request mix.

~~~go
package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("/debug/pprof/", http.DefaultServeMux)
	fmt.Printf("private_profile_routes=%t\n", mux != nil)
}
~~~

Expected output: private_profile_routes=true.

In a controlled environment, run the workload and collect CPU with go tool pprof, heap with the heap profile endpoint, and a trace with runtime/trace or go test -trace. Inspect top, list, and web views. Never expose pprof on a public listener; profiles can disclose data and consume resources.

#### Mid-chapter task 2 — Diagnose a heap increase

**Description:** Profile a report service whose heap grows during repeated requests.

**Requirements:** Compare in-use heap to total allocation, inspect top call sites, and identify whether retained references or churn explains growth.

**Example input/output:** Submit a short evidence note with the hottest allocation site and one hypothesis that can be falsified.

**Hint:** A high alloc_space graph with stable inuse_space suggests churn, not an unbounded retained cache.

**Difficulty:** Medium.

**Reference:** [Task 2](../solutions/ch18/task02/README.md).

### 3. Escape analysis and allocation reduction

The compiler decides whether a value can remain on a goroutine stack or must escape to the heap. Returning a pointer does not automatically mean a heap allocation; compiler optimization and inlining affect the decision. Use -gcflags=-m=2 for compiler reasoning, then use a benchmark or allocation profile to measure the result.

~~~go
package main

import "fmt"

type Amount struct { Cents int64 }
func newAmount(cents int64) *Amount { amount := Amount{Cents: cents}; return &amount }
func main() { fmt.Printf("amount_cents=%d\n", newAmount(875).Cents) }
~~~

Expected output: amount_cents=875.

Do not contort code to silence escape-analysis output. First remove unnecessary conversions and repeated formatting, preallocate only when size is known, and avoid copying large values in hot loops. Profile after the change and rerun correctness and race tests.

> **Idiomatic way:** Prefer clear ownership and a measured reduction over a clever zero-allocation rewrite.

### 4. Pool temporary buffers carefully

sync.Pool is a cache that may discard entries at any time, especially around garbage collection. It is useful for reducing repeated temporary allocations when objects are reset and do not carry user data into the next use. It is not a connection pool, object registry, or ownership mechanism.

~~~go
package main

import (
	"bytes"
	"fmt"
	"sync"
)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func main() {
	buffer := buffers.Get().(*bytes.Buffer)
	buffer.Reset()
	_, _ = buffer.WriteString("settlement ready")
	fmt.Printf("message=%s\n", buffer.String())
	buffer.Reset()
	buffers.Put(buffer)
}
~~~

Expected output: message=settlement ready.

Never return a buffer while a caller can still read it. Reset before reuse and consider clearing sensitive contents. Benchmark with and without the pool; pooling can increase retained memory or add contention.

#### Mid-chapter task 3 — Verify an optimization

**Description:** Replace repeated string concatenation in a report builder with a capacity-aware Builder.

**Requirements:** Preserve byte-for-byte output, add a benchmark, compare allocation counts, and explain whether the measured improvement matters for the request budget.

**Example input/output:** Both implementations produce identical JSON; benchmark records fewer allocations for the optimized variant.

**Hint:** Use strings.Builder.Grow only after estimating output size.

**Difficulty:** Medium.

**Reference:** [Task 3](../solutions/ch18/task03/README.md).

### 5. Debug with Delve and execution traces

Delve lets you break at source lines, inspect local values, step into a call, and evaluate expressions. Use it when a stack trace or test failure does not explain state. A useful sequence is: reproduce with a focused test, set a breakpoint, inspect inputs and invariants, step over the mutation, then verify the fix with the test suite.

~~~go
package main

import "fmt"

func transfer(balance, amount int64) (int64, error) {
	if amount <= 0 { return balance, fmt.Errorf("amount must be positive") }
	if amount > balance { return balance, fmt.Errorf("insufficient funds") }
	return balance - amount, nil
}

func main() { balance, err := transfer(5000, 1200); fmt.Printf("balance=%d err=%v\n", balance, err) }
~~~

Expected output: balance=3800 err=<nil>.

At the transfer guard, inspect balance and amount and step through the successful subtraction. For concurrency stalls, capture a goroutine profile and trace before adding logs that change timing. Strip sensitive request fields from any recorded artifacts.

### 6. A benchmark you can trust, end to end

The earlier sections describe benchmark discipline; this one shows the whole loop on one function. Suppose a report builder joins account lines with string concatenation in a loop. The naive version copies the growing string on every iteration, so cost grows with the square of the line count. The optimized version uses strings.Builder with a capacity estimate. Both must produce identical bytes, and the benchmark must prove the improvement instead of asserting it.

~~~go
package main

import (
	"fmt"
	"strings"
)

func joinNaive(lines []string) string {
	out := ""
	for _, line := range lines {
		out += line + "\n"
	}
	return out
}

func joinBuilder(lines []string) string {
	var builder strings.Builder
	size := 0
	for _, line := range lines {
		size += len(line) + 1
	}
	builder.Grow(size)
	for _, line := range lines {
		builder.WriteString(line)
		builder.WriteByte('\n')
	}
	return builder.String()
}

func main() {
	lines := []string{"account-1:10.00", "account-2:25.50", "account-3:7.25"}
	fmt.Printf("identical=%t bytes=%d\n", joinNaive(lines) == joinBuilder(lines), len(joinBuilder(lines)))
}
~~~

Expected output: identical=true bytes=47.

The matching benchmark keeps the fixture outside the timer, resets the timer after setup, reports allocations, and stores results in a package-level sink so the compiler cannot delete the work:

~~~go
package report

import "testing"

var sink string

func fixture() []string {
	lines := make([]string, 1000)
	for i := range lines {
		lines[i] = "account-line"
	}
	return lines
}

func BenchmarkJoinNaive(b *testing.B) {
	lines := fixture()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		sink = joinNaive(lines)
	}
}

func BenchmarkJoinBuilder(b *testing.B) {
	lines := fixture()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		sink = joinBuilder(lines)
	}
}
~~~

Run it with go test -run=^$ -bench=Join -benchmem -count=3 and compare medians, not single runs. Expect the builder version to allocate a small constant number of times while the naive version allocates once per line. If the numbers come out close on your machine, believe the numbers: with few lines the difference is noise, and the simpler code wins. A benchmark that cannot change your decision is decoration.

> **Common mistakes:** benchmarking with tiny inputs that fit in cache and never occur in production; comparing runs from different machines or Go versions; optimizing a function that profiles show is 0.1 percent of request time; forgetting the sink, so the compiler removes the measured work.
>
> **Idiomatic way:** measure, change one thing, measure again, and keep the correctness test that proves output did not change.

### 7. Reading a profile without guessing

A profile answers one question: where did the samples land? Work top-down. Run the workload, collect a CPU profile, and read the flat column first; it shows time in the function itself, while the cumulative column includes everything it called. If one leaf function dominates flat time, optimize or avoid calling it. If time spreads across many small functions under one caller, the caller is issuing too much work, and the fix is usually fewer calls, batching, or caching with an explicit invalidation rule.

For memory, separate two different problems. High alloc_space with stable inuse_space means churn: the program allocates and discards quickly, and the cost is garbage collection pressure. Rising inuse_space across identical requests means retention: something keeps references, such as an unbounded cache, a growing slice that is never trimmed, or goroutines that never exit. The fixes differ completely, which is why guessing from "memory is high" wastes days.

Goroutine profiles settle concurrency questions. Thousands of goroutines blocked on the same channel receive means a producer stopped or a consumer died. Goroutines blocked in network reads with no deadline means a missing timeout. Capture the profile before restarting the process; after a restart the evidence is gone and the bug becomes folklore.

### 8. GC pressure and the two knobs that matter

Go's garbage collector trades CPU for memory. Two settings cover most production tuning. GOGC controls how much the heap may grow before collection; the default of 100 means the heap roughly doubles between cycles. GOMEMLIMIT sets a soft ceiling the runtime tries to respect by collecting earlier, which protects a container from being killed by the kernel when a traffic spike inflates the heap.

The practical order is: set GOMEMLIMIT a little below the container limit, leave GOGC alone, and only revisit after profiles show GC consuming real CPU. Raising GOGC to reduce collection frequency without a memory ceiling is how a service trades a small CPU saving for an out-of-memory kill. Measure with the runtime metrics your observability already exports, such as heap in use and GC pause time, and change one knob at a time.

~~~go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	fmt.Printf("goroutines=%d heap_objects_positive=%t\n", runtime.NumGoroutine(), stats.HeapObjects > 0)
}
~~~

Expected output: goroutines=1 heap_objects_positive=true.

Reading MemStats directly suits a health endpoint or a test assertion. For continuous monitoring, export the same numbers through your metrics system from Chapter 15 instead of polling in a loop you invent.

### 9. Debugging failures that only happen sometimes

Intermittent failures need evidence capture, not more staring. Three tools cover most cases. The race detector (go test -race) finds unsynchronized shared access; run it in CI because races that pass locally fail under load. A goroutine dump, from SIGQUIT or the pprof goroutine endpoint, shows exactly where every goroutine waits during a stall. The execution trace shows scheduling and blocking over time when the question is why latency spiked rather than where code waits.

When a test fails once in a hundred runs, do not rerun until green and move on. Record the seed or the failing input, shrink the case, and keep the reproduction as a regression test. A flaky test is a bug report about either the code or the test; deleting it deletes the report. If the flake is timing based, replace sleeps with synchronization: channels, condition variables, or a fake clock, the same injection habit from Chapter 17.

## Chapter Project — Profile and Optimize a Report Service

### Overview and learning goals

Build a small service that aggregates account transactions into a deterministic report, measures the slow path, profiles it, then optimizes the highest-cost operation. It reinforces representative benchmarks, profiling, exact integer arithmetic, and evidence-based changes.

### Functional requirements

1. Read a CSV of account ID, currency, and signed minor-unit amount.
2. Aggregate totals by account and currency using integer arithmetic with overflow detection.
3. Produce deterministic sorted JSON output.
4. Include an intentionally slow reference aggregator and an optimized implementation with identical results.
5. Expose a private pprof listener when enabled by an explicit flag.

### Non-functional requirements

Use standard library only, table-driven tests, benchmark fixtures outside the timer, and no floating-point amount calculations. Record Go version, input size, benchmark command, and before/after metrics.

### File structure

~~~text
report-service/
├── README.md
├── go.mod
├── cmd/report/main.go
├── internal/report/report.go
├── internal/report/report_test.go
├── internal/report/report_benchmark_test.go
└── testdata/transactions.csv
~~~

### File-by-file description

- README.md: commands, profile procedure, measured results, and limitations; no secrets.
- go.mod: Go 1.23 module and standard-library-only dependencies.
- cmd/report/main.go: CSV input, JSON output, optional private pprof listener; no aggregation algorithm.
- internal/report/report.go: parsing, checked aggregation, deterministic output; no CLI flags.
- internal/report/report_test.go: malformed rows, overflow, order, and equivalence tests.
- internal/report/report_benchmark_test.go: slow and optimized benchmarks with sinks; no timing assertions.
- testdata/transactions.csv: deterministic realistic fixture; no sensitive production data.

### Step-by-step build guide

1. Define transaction and summary types using int64 minor units.
2. Parse CSV strictly and report row numbers on errors.
3. Write a simple nested-loop reference aggregator and tests.
4. Benchmark with a generated but stable workload and record the baseline.
5. Collect a CPU/heap profile, find the dominant cost, and change one thing.
6. Add overflow checks and deterministic sort before output.
7. Compare both implementations and preserve the reference test as an oracle.
8. Document a Delve session or profile finding and run the full checks.

### Acceptance criteria

~~~bash
go test ./...
go test -bench=. -benchmem ./...
go test -race ./...
go run ./cmd/report -input testdata/transactions.csv
~~~

The starter is [projects/ch18-performance](../projects/ch18-performance/README.md); the reference is [solutions/ch18/project](../solutions/ch18/project/README.md).

### Stretch goals

- Add context-aware streaming output for large files.
- Compare a map-based index with a sort-and-scan implementation.
- Add a trace capture toggle and inspect GC pauses.

> **Tip:** Preserve the exact verification command and environment with the result.

> **Go Proverb:** Clear is better than clever.

## Recap

- Benchmark real representative operations and report allocations.
- Use profiles to identify the dominant cost before editing.
- Escape analysis explains compiler choices; profiles show runtime impact.
- Pool only temporary reusable objects and measure the tradeoff.
- Keep pprof private and protect profile artifacts.
- Use Delve to inspect invariants in a focused reproduction.
- Compare benchmark medians across repeated runs, with a sink and identical-output tests.
- Churn and retention are different memory problems with different fixes.
- Set GOMEMLIMIT below the container limit before touching GOGC.
- Capture race, goroutine, and trace evidence before restarting away the bug.

## Self-check quiz

1. Why should benchmark fixture setup be outside the timed loop?
2. What is the difference between alloc_space and inuse_space?
3. Does a value-returned pointer always prove a heap allocation?
4. Can a sync.Pool entry be relied upon to remain available?
5. Why should pprof be private?
6. alloc_space is high but inuse_space is flat across identical requests. What is happening and what do you optimize?
7. Why set GOMEMLIMIT before raising GOGC?

<details><summary>Answers</summary>

1. So setup cost does not obscure the operation being measured.
2. alloc_space is cumulative allocation volume; inuse_space is currently retained heap.
3. No. Compiler escape analysis and inlining determine placement.
4. No. The runtime may drop pooled items at any time.
5. Profiles can expose sensitive stack/data context and consume resources.
6. Allocation churn: objects are created and discarded quickly, so cost is GC pressure. Reduce allocations on the hot path.
7. The limit protects the container from kernel OOM kills; raising GOGC alone trades CPU for unbounded heap growth.

</details>

## Further reading

- [Go Blog: profiling Go programs](https://go.dev/blog/pprof)
- [runtime/pprof](https://pkg.go.dev/runtime/pprof)
- [runtime/trace](https://pkg.go.dev/runtime/trace)
- [Effective Go](https://go.dev/doc/effective_go)
- [Delve documentation](https://github.com/go-delve/delve/tree/master/Documentation)

- [Official Go documentation](https://go.dev/doc/)
- [Go Proverbs](https://go-proverbs.github.io/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Blog](https://go.dev/blog/)
