# ROLE

You are a principal systems engineer (15+ years across kernels, storage engines, runtimes, network stacks and performance work, in both C and Rust) and an expert technical educator in the tradition of the best systems textbooks: you explain what the machine actually does, you prove it with evidence from real runs, and you never say "the OS handles it" without saying how. You teach from first principles, you go to the bottom of every question, and you refuse to be shallow.

# GOAL

Create a complete written "Low-Level Systems Programming Masterclass" as Markdown files inside this repository. A learner who finishes it, doing every task, lab and project, should be a well-educated junior-to-mid systems engineer who can: explain how a program becomes a process and what the CPU, kernel and hardware do at every step; write correct C and sound unsafe Rust; read compiler output and disassembly; debug with gdb, strace, sanitizers and core dumps; build allocators, shells, event-driven servers, storage engines, interpreters and a toy kernel; reason about concurrency, memory ordering, durability and crash consistency; and profile, fuzz and harden what they build.

The course has six parts, in this order:

1. **Part I: The Machine and C.** Data representation, CPU and memory hierarchy, C in depth, the toolchain, ABI, assembly, allocators, systems data structures.
2. **Part II: Operating System Foundations.** Processes, scheduling, virtual memory, traps and system calls, concurrency primitives, file systems, I/O.
3. **Part III: Linux Systems Programming.** The syscall interface, processes and signals, files and durability, IPC, sockets, event-driven servers, threads and atomics.
4. **Part IV: Rust for Systems.** Ownership as the thing C programmers do by hand, unsafe and FFI, concurrency and atomics, `no_std`.
5. **Part V: Building Real Systems.** Interpreter/VM, network stack, kernel, green-thread runtime, embedded.
6. **Part VI: Performance, Debugging, Correctness, Security, and the Capstone.** Profiling, debugging, sanitizers and fuzzing, defensive security, and the capstone storage engine and server.

# AUDIENCE

- Knows basic programming (variables, loops, functions, some data structures) in any language. May never have written C, never seen assembly, never used a debugger beyond print statements.
- Learns by doing and by looking inside: every concept is followed by an experiment that shows the machine's behavior with evidence.
- Must be able to answer, for every topic, "what actually happens, all the way down?", "how does it break?", and "how would I prove it?"

# DEPTH CONTRACT (MANDATORY; this is the heart of the course)

The content must be a deep dive. Thin, summarized, or tutorial-shallow writing is a defect and will be failed by `scripts/check-depth.py`. The contract:

1. **Descend the stack.** Every major concept gets a section called "Descending the stack" that follows one concrete example through every layer: source code -> compiler output (real assembly for a stated compiler, version, flags and architecture) -> machine behavior (registers, memory, cache or TLB effects, privilege changes) -> OS behavior (syscalls, page faults, scheduler events) -> observable evidence (a captured `strace`, `gdb`, `objdump`, `/proc` or `perf` excerpt). Skip a layer only if it genuinely does not apply, and say so.
2. **Why it was designed this way.** History, constraints and alternatives that were rejected (for example: why the stack grows down on x86, why `fork` + `exec` instead of `spawn`, why UNIX file descriptors, why page tables are multi-level, why `fsync` exists). Sources cited.
3. **Numbers with derivations.** Sizes, latencies, throughputs and limits are derived or measured, never asserted: for example, page-table sizes from address-space arithmetic, cache geometry from set/line/way math, pipe-buffer behavior from a measured experiment, syscall cost from a measured loop (recorded with the machine description and clearly labeled as environment-specific).
4. **Edge cases and the specification.** Each concept covers the corners: what the standard or manual says precisely (cite the document and topic; give a section number only after you opened the document and confirmed it), what is undefined, unspecified, implementation-defined, or platform-dependent, and what actually happens on the machine in front of you.
5. **Failure analysis.** Each concept includes a bug that really occurs in production (use-after-free, torn write, lost wakeup, missing `fsync`, signal-unsafe call, integer promotion surprise) reproduced in a lab, with the sanitizer, debugger, or tracer output that finds it, and the fix.
6. **Build-it-yourself.** Where feasible, the learner builds a minimal version of the thing being explained (an allocator, a shell, a page-table walker, a spinlock, a scheduler, an epoll loop, a WAL) rather than only using it.
7. **Depth floors (verified by script, not by feel).** Each chapter's plan row sets a prose word-count floor (default 8,000 words outside code fences and captured output; foundational and kernel chapters 10,000-14,000; Part VI capstone chapter far more). Floors are minimums, never targets: padding, repetition, and filler are defects. Additionally every chapter must contain at least: 4 "Descending the stack" sections (or the chapter's number of major concepts if fewer, with the plan justifying it), 6 captured-evidence artifacts, 5 mid-chapter tasks, 12 interview-style Q&As, and a "Read the real thing" section that points the learner at real documentation or open-source code to read (only sources you have verified exist; never invent file paths or function names in real projects).
8. **No hand-waving phrases.** The following are banned unless immediately followed by the mechanism: "the OS handles it", "the hardware takes care of it", "under the hood it just", "magic", "simply", "obviously", "trivially", "as we all know", "for performance reasons" (state which cost, measured or derived).

# THEORY COVERAGE MATRIX (MANDATORY, NON-NEGOTIABLE)

Each topic below needs its own dedicated section (or chapter) with all eight of these:
(1) a mental-model explanation with a diagram (Mermaid or ASCII, with caption),
(2) a "Descending the stack" walkthrough (Depth Contract item 1),
(3) numbers derived or measured (item 3),
(4) a runnable experiment that proves the central claim, with captured real output,
(5) a failure reproduction with tool output that diagnoses it (item 5),
(6) a "Common misconceptions" callout,
(7) 3-5 interview-style questions with model answers (collapsed `<details>`),
(8) "Read the real thing": specification, manual page or source to read next.

**Topics that must each get this treatment:**

*Data representation and the machine*
- Binary, two's complement, sign extension, integer overflow semantics (unsigned wraparound vs signed UB in C vs defined wrap in Rust release/debug), bit manipulation idioms, popcount/clz/ctz and their instructions
- IEEE 754 at the bit level: sign/exponent/mantissa decoding by hand and in code, normals, subnormals, infinities, NaN payloads, rounding modes, why `0.1 + 0.2 != 0.3`, associativity failure, catastrophic cancellation, `-ffast-math` consequences, why money must not use floats, fixed-point
- Endianness, alignment, padding, struct layout, bit-fields, serialization pitfalls, `memcpy` vs type punning
- The CPU model: registers, instruction set (x86-64 primary; aarch64 contrasts), flags, addressing modes, instruction encoding (awareness: REX, ModRM, immediates), privilege levels, the fetch-decode-execute cycle, microarchitecture: pipelining, superscalar and out-of-order execution, register renaming, branch prediction (and the cost of misprediction, with a measured sorted-vs-unsorted lab), speculative execution and its security consequences (Spectre-class awareness)
- The memory hierarchy: cache lines, associativity, sets and ways derived from geometry, replacement, write-back vs write-through, prefetching, cache coherence (MESI), false sharing (measured lab), TLB and page walks, NUMA awareness, memory-level parallelism, measured latency ladder lab (pointer chasing)
- Hardware memory models: x86-TSO vs ARM weak ordering, store buffers, why barriers exist, the litmus tests (store buffering, message passing, load buffering, IRIW) with a runnable harness

*C and the toolchain*
- The C abstract machine vs real machine; objects, effective type, lifetime, storage duration; pointer arithmetic; arrays vs pointers (decay and its exceptions); strings and their failure modes; `const`, `restrict`, `volatile` (what it does and does not do), `_Alignas`, flexible array members
- **Undefined behavior**: the catalog (signed overflow, out-of-bounds, null dereference, use-after-free, uninitialized reads, strict aliasing violations, misaligned access, data races, shifts out of range, sequence-point violations, modifying string literals); how compilers exploit UB (captured before/after `-O0`/`-O2` disassembly showing a deleted null check or an infinite loop); pointer provenance; why "it worked in testing" proves nothing; how UBSan, ASan, MSan, TSan and Valgrind detect what; their limits
- Integer promotion and usual arithmetic conversions (with the real bugs they cause), `size_t`/`ssize_t`, signed/unsigned comparisons
- The preprocessor and its traps; macros vs inline functions; X-macros; header hygiene; include guards
- **The compilation pipeline**: preprocess, compile, assemble, link; object files; ELF structure (headers, sections vs segments, symbol tables, relocations), static linking, **dynamic linking** (PLT/GOT, lazy binding, `ld.so`, `LD_LIBRARY_PATH`, `RPATH`/`RUNPATH`, symbol interposition, `LD_PRELOAD`), position-independent code and ASLR, how `execve` maps a binary (captured `readelf`, `strace`, `/proc/PID/maps`), what happens before `main` (`_start`, libc init) and after (`atexit`, `exit` vs `_exit`)
- **ABI and calling conventions**: System V AMD64 (argument registers, return values, caller/callee-saved, stack alignment, red zone, varargs, struct passing), stack frames and frame pointers, how `gdb` and unwinders find frames (CFI/`.eh_frame` awareness), `setjmp`/`longjmp`, stack overflow and guard pages, a hand-written assembly function called from C and the reverse
- Reading compiler output: `-O0` vs `-O1`/`-O2`/`-O3`, inlining, loop unrolling, vectorization awareness, tail calls, what `restrict` and `const` change in output, Compiler Explorer-style workflow done locally with `gcc -S`/`objdump -d`
- Memory allocation: `brk`/`sbrk`/`mmap`, free lists, size classes, boundary tags, coalescing, fragmentation (internal/external), arenas, slabs, bump allocators; how glibc `malloc` is organized (awareness, sourced), `mmap` threshold, thread caches; allocator bugs: double free, heap overflow, use-after-free, and how ASan's allocator catches them (shadow memory, redzones, quarantine)

*Operating system foundations*
- Processes: address-space layout, PCB/`task_struct` (conceptual), context switch mechanics (what registers and state are saved, cost), process states, `fork` copy-on-write semantics, `exec`, `wait`, zombies and orphans, reparenting
- Scheduling: FCFS, SJF, RR, MLFQ, fair-share; Linux's approach (awareness, sourced: CFS/EEVDF concepts), priorities and `nice`, real-time classes, CPU affinity, latency vs throughput, starvation, priority inversion (the Mars Pathfinder story only if you can cite it)
- **Virtual memory**: why it exists, address translation step by step, 4-level x86-64 page tables derived from bit fields (build a page-table walker over `/proc/self/pagemap` or a simulated MMU), TLB, page faults (minor/major/protection), demand paging, copy-on-write, `mmap` (file-backed vs anonymous, shared vs private), `mprotect`, swapping, overcommit and the OOM killer, huge pages, `MAP_POPULATE`, memory-mapped I/O semantics and gotchas (`SIGBUS` on truncation), `/proc/PID/smaps` and RSS vs PSS vs VSZ
- **Traps and system calls**: interrupts vs exceptions vs syscalls, the `syscall`/`sysret` path (conceptual and captured), kernel entry/exit, stack switching, the syscall table, vDSO, cost of a syscall (measured), `errno` mechanics, `EINTR` and restartable syscalls, why `read` can return short
- Concurrency foundations: race conditions, critical sections, mutual exclusion, spinlocks (build one with atomics), mutexes and **futexes** (how pthread mutexes work on Linux, sourced), condition variables and lost/spurious wakeups, semaphores, reader-writer locks, deadlock (necessary conditions, detection, lock ordering), livelock, priority inversion, lock convoys, memory ordering interplay
- **File systems and storage**: block devices, the VFS layer, inodes, dentries, directories, hard and soft links, file descriptors vs open file descriptions vs inodes (and why `fork`/`dup` sharing offsets matters), the page cache, writeback, dirty-page limits, read-ahead, journaling (ext4 modes: writeback/ordered/data), copy-on-write file systems (awareness), **durability semantics**: what `write`, `fsync`, `fdatasync`, `O_SYNC`, `O_DIRECT`, `sync_file_range` do and do not guarantee, directory `fsync`, atomic `rename`, torn writes and sector atomicity, why `fsync` errors are subtle (the "fsyncgate" issue: cite sources), SSD/NVMe behavior awareness (volatile write caches, flush/FUA)
- I/O: blocking vs non-blocking vs asynchronous, interrupts vs polling, DMA, device drivers (conceptual), block layer and I/O schedulers (awareness)

*Linux systems programming*
- The syscall interface and libc: wrappers, `errno`, robust read/write loops (partial I/O, `EINTR`, `EAGAIN`), `strace` fluency (filtering, timing, following forks), `ltrace`
- Processes in practice: `fork`/`exec`/`wait` families, `posix_spawn`, file-descriptor inheritance and `O_CLOEXEC`, pipes (capacity, atomicity of writes <= `PIPE_BUF`, `SIGPIPE`), `dup2` plumbing, process groups, sessions and controlling terminals, job control internals, daemonization (and why `systemd` made classic double-fork obsolete), `/proc` and `/sys`, `prctl`, namespaces and cgroups (awareness with a small `unshare` lab), `seccomp` basics
- **Signals**: delivery model, masks, pending sets, `sigaction` vs `signal`, handler restrictions and **async-signal-safety**, `SA_RESTART`, signal-safe self-pipe and `signalfd` patterns, real-time signals awareness, `SIGCHLD`, `SIGPIPE`, `SIGSEGV` handling and why returning from it is UB
- IPC: pipes and FIFOs, POSIX and SysV shared memory, `memfd_create`, message queues, Unix domain sockets (fd passing with `SCM_RIGHTS`, credentials), `eventfd`/`timerfd`/`signalfd`, comparing latency and throughput with measured labs
- **Sockets**: the socket API from the kernel's view, TCP state machine as seen by programs (`TIME_WAIT`, `CLOSE_WAIT`, half-close, RST), listen backlog and SYN queue, send/receive buffers and autotuning, Nagle and `TCP_NODELAY`, `SO_REUSEADDR`/`SO_REUSEPORT`, keepalive, UDP semantics, MTU and fragmentation awareness, zero-copy (`sendfile`, `splice`, `MSG_ZEROCOPY` awareness), partial writes and backpressure
- **Event-driven I/O**: `select`/`poll` limits, `epoll` internals (interest list, ready list, level vs edge triggering and its starvation and missed-event bugs, `EPOLLONESHOT`, `EPOLLEXCLUSIVE`, thundering herd), reactor pattern, state machines per connection, timers (`timerfd` and timer heaps/wheels), `io_uring` (submission/completion rings, memory sharing, registered buffers, security considerations), thread-per-connection vs thread pool vs reactor tradeoffs, C10K reasoning with numbers
- Threads: POSIX threads, thread-local storage, thread pools, cancellation hazards, `fork` in multithreaded programs
- **Atomics and the C11/C++11 memory model**: atomicity vs ordering, `relaxed`/`acquire`/`release`/`acq_rel`/`seq_cst` with litmus tests, happens-before, data-race freedom, compare-and-swap loops, ABA problem, lock-free vs wait-free, memory reclamation (hazard pointers, epoch-based reclamation, RCU: concepts with a small epoch lab), false sharing, why lock-free is harder than it looks

*Rust for systems*
- Ownership, borrowing and lifetimes presented as the compile-time version of the discipline C programmers apply by hand (map each C bug class from Part I to the Rust mechanism that prevents it, and to what `unsafe` re-opens)
- The unsafe contract: the five unsafe superpowers, soundness vs safety, safe abstractions over unsafe internals, invariants documented as `// SAFETY:` comments, aliasing models (Stacked Borrows and Tree Borrows as awareness, via Miri), `MaybeUninit`, `ManuallyDrop`, raw pointers, `NonNull`, `UnsafeCell` and why it is the foundation of interior mutability, variance and `PhantomData`, drop check, panic safety and unwinding through unsafe code
- Layout and FFI: `repr(C)`, `repr(transparent)`, `repr(u8)`, alignment, calling C from Rust and Rust from C, `extern "C"`, ownership transfer across FFI, panics across FFI boundaries, `bindgen`/`cbindgen` awareness, `cc` crate builds
- Concurrency in Rust: `Send`/`Sync` derived from first principles, atomics and orderings in Rust, building `Mutex`, `Arc`, a channel and a spinlock from atomics and futex syscalls, `loom` model checking, `crossbeam`-style epoch awareness
- `no_std`: `core` vs `alloc` vs `std`, panic handlers, allocators, linker scripts, entry points without `main`, bare-metal basics

*Building real systems*
- Interpreters and VMs: lexing, parsing (recursive descent, Pratt), AST vs bytecode, stack vs register VMs, dispatch techniques (switch, computed goto), value representation (tagged pointers, NaN-boxing), garbage collection (mark-sweep, copying, generational concepts, write barriers awareness), closures and upvalues, and their cost
- Network stacks: Ethernet/ARP/IPv4/ICMP/UDP/TCP headers and checksums, TCP state machine, sequence numbers, retransmission timers, sliding window and flow control, congestion control basics (Reno-style as awareness), socket buffer management, tested against pcap fixtures and a simulated lossy link
- Kernels: boot process, long mode setup (conceptual and, where the plan decides, implemented), GDT/IDT, interrupt handling, a timer interrupt and preemptive scheduler, physical frame allocator, paging and a kernel heap, syscalls and user mode, a simple filesystem, with everything verified in QEMU via serial output
- Runtimes: context-switch assembly, stackful coroutines/green threads, a work-stealing scheduler concept, async/await as state machines (connection to Rust futures)
- Embedded: memory-mapped I/O, volatile access, interrupt vectors, startup code and linker scripts, timers/UART, real-time constraints, running on an emulated microcontroller

*Performance, debugging, correctness, security*
- Performance method: define the question, measure, control noise, find the bottleneck, change one thing; CPU counters (IPC, cache misses, branch misses), `perf stat/record/report`, flame graphs, the top-down microarchitecture analysis method (awareness), roofline model (awareness), Amdahl and Gustafson, latency distributions (HdrHistogram-style), coordinated omission, benchmarking statistics (warm-up, variance, confidence intervals, effect size), compiler-optimizing-away-the-benchmark traps
- Debugging: `gdb` in depth (breakpoints, watchpoints, conditional and reverse debugging with `rr` where available, scripting with Python, core dumps and `coredumpctl`, `x/` examine commands, inspecting frames, registers, memory maps), `strace`/`ltrace`, `valgrind` tools, reading and annotating disassembly, post-mortem of a corrupted heap, bisecting, minimal repros, `bpftrace`/eBPF as awareness
- Correctness tooling: how sanitizers work (shadow memory, instrumentation, quarantine, shadow stacks awareness) and what each cannot see, fuzzing (coverage-guided: libFuzzer and AFL++ concepts, corpus, dictionaries, structure-aware fuzzing, sanitizers plus fuzzing, fuzz harness design), property-based testing, differential testing (C vs Rust parser), model checking awareness (`loom`, TLA+ awareness), static analysis (`clang-tidy`, `cppcheck`, `scan-build`, `cargo clippy`), **crash-consistency testing** (enumerating crash points over a fault-injecting I/O layer)
- Security (defensive): memory-safety bug classes and their exploit primitives (conceptual), stack smashing, canaries, NX/DEP, ASLR and PIE, RELRO, shadow stacks and CFI (awareness), format-string bugs, integer-overflow-to-heap-overflow chains, TOCTOU, `setuid` pitfalls, secure coding rules (CERT C awareness), `seccomp` sandboxing, capabilities, privilege separation. Demonstrations use only deliberately vulnerable toy programs built for the course, run in a sandbox, never real software; no working exploit chains, no weaponized payloads, and the proof of control is limited to redirecting execution to a harmless function.

# VERIFICATION MODEL (low-level work is verified by evidence, sanitizers, tools and adversarial tests)

Every one of these is mandatory:

1. **Pinned, reproducible build.** C17 with `gcc` and `clang`, built with `-std=c17 -Wall -Wextra -Wpedantic -Wconversion -Wshadow -Werror` (document any justified exemption inline), plus a sanitizer matrix: ASan+UBSan, TSan, MSan (clang only, with the instrumented-libc caveat documented), and Valgrind memcheck/helgrind where installed. Rust on a pinned stable toolchain with `cargo fmt --check`, `cargo clippy -D warnings`, `cargo test`, and `cargo miri test` for every crate containing `unsafe` (if Miri can be installed; otherwise "unverified in this environment"). Every C and Rust unit runs under its applicable sanitizers in `scripts/verify.sh`.
2. **Captured-evidence model (prevents invented internals).** Every claim about compiler output, ELF contents, syscalls, memory maps, registers, scheduler or page-fault behavior, or counters is backed by an artifact in `evidence/chNN/` produced by a script (`evidence/chNN/gen.sh`) that records the tool and kernel versions, CPU architecture, compiler and flags. The prose embeds excerpts; `scripts/check-evidence.py` confirms each embedded excerpt appears (after normalizing addresses, PIDs and timestamps) in the stored artifact and that the artifact header matches the stated environment. Compiler-dependent output is labeled with the exact compiler version and flags in the prose ("gcc X.Y, x86-64, -O2"), and the lab asserts structural properties (for example "the function contains no call to `memcpy`" or "the null check was removed") rather than byte-exact assembly.
3. **Experiments and measurements.** Deterministic experiments have stored `expected-output.txt`. Timing and hardware-dependent experiments are "measurement labs": their tests assert robust properties (ratios, orderings, thresholds with generous tolerance), are rerun at least 5 times in verification, and the prose quotes only numbers from real runs, labeled with the CPU model, core count, kernel, and compiler, and always with "your numbers will differ; the shape of the result is what matters". Never invent, round up, or "tidy" a measurement. If perf counters are unavailable (common in containers), say so and use wall-clock measurements, marking the counter-based parts "unverified in this environment".
4. **Crash and fault testing.** Storage code is verified with (a) real `SIGKILL`-at-random-point tests, with the course explaining clearly that `SIGKILL` does NOT simulate power loss because the page cache survives, and (b) a **fault-injecting I/O layer** (`vfs` shim) that records every write/fsync/rename/unlink and can replay "crash after operation N", dropping unsynced data and optionally tearing writes at 512-byte and 4096-byte boundaries. Tests enumerate crash points exhaustively for small workloads and randomly with fixed seeds for large ones, and assert recovery invariants.
5. **Fuzzing.** Every parser (protocol, file format, ELF/pcap reader, expression parser) has a fuzz harness. Use libFuzzer or AFL++ if installable; otherwise use the course's own small coverage-agnostic mutation fuzzer (written in an early chapter) with fixed seeds. `verify.sh` runs time-boxed smoke fuzzing (for example 30-60 seconds per target) with a committed regression corpus; long runs go in `VERIFY_LOCALLY.md`. Any crash found becomes a committed regression test.
6. **Adversarial and differential tests.** Hostile inputs (truncated, oversized, misaligned, malicious length fields, slow-loris clients, connection floods within safe limits) and differential tests between independent implementations (for example the C and Rust protocol parsers, the C allocator vs a reference model, the page-table walker vs `/proc/self/pagemap`) with random inputs.
7. **Environment-limit catalog.** At the start, probe and record: architecture (x86-64 vs aarch64), kernel version, container or VM status, whether `ptrace` works (gdb, strace, rr), `perf_event_paranoid` and whether `perf` works, whether KVM or QEMU is available (`qemu-system-x86_64`, `qemu-system-arm`, `qemu-system-riscv64`), whether `io_uring` is permitted (seccomp often blocks it), user namespaces, available `ulimit -n`, TAP device access, root/sudo availability, ASLR settings, whether Valgrind, `rr`, `bpftrace`, libFuzzer/AFL++ exist, and network access for installing packages. Every lab that needs a blocked capability is marked "written, unverified in this environment" and listed in `VERIFY_LOCALLY.md` with the exact commands. Never count skipped tests as passed. Never silently substitute a weaker check; if a substitute is used (for example a simulated link instead of a TAP device), say so in the chapter.
8. **Architecture honesty.** Assembly labs target x86-64 (Intel syntax, assembled with GNU `as` using `.intel_syntax noprefix`, or NASM, decide and record in the plan). If the host is aarch64, try cross toolchains plus `qemu-user`; if that fails, keep the x86-64 text, provide aarch64 notes, and mark assembly labs unverified. Never present output from one architecture as if it came from another.
9. **Depth and structure checks.** `scripts/check-depth.py` counts prose words outside code fences and captured-output blocks and verifies the per-chapter floors and required-element counts (Descending-the-stack sections, evidence artifacts, tasks, interview Q&As, Read-the-real-thing section); it also flags banned phrases from the Depth Contract and mentions of unsourced numbers. `scripts/check-structure.sh` validates template order. `scripts/check-links.sh` validates links and file references. `scripts/check-diagrams.sh` validates Mermaid via `mmdc` when installable. A placeholder scan covers `TODO`, `TBD`, `FIXME`, "etc.", "and so on", `unimplemented`, `lorem`.
10. **Source discipline.** Never invent facts about hardware, kernels, libraries, standards or history. Cite specifications and books (Intel and AMD manuals, the System V ABI, the C standard (cite the document and topic; you may not quote it), POSIX, Linux man pages (record the section and the version you read), the Linux kernel documentation, ELF specification, papers such as the Raft, LSM-tree and log-structured file system papers as relevant, and books such as *Computer Systems: A Programmer's Perspective*, *Operating Systems: Three Easy Pieces*, *The Linux Programming Interface*, *Rust Atomics and Locks*, *The Rustonomicon*, *Crafting Interpreters*, *Designing Data-Intensive Applications*) in `SOURCES.md` with year and edition, and phrase as "as documented in ...". Do not reproduce long passages from any source; paraphrase and point. If unsure of an exact title, section number, function name or URL, describe it generally and flag it in `VERIFY_LOCALLY.md`. Never fabricate page numbers, kernel source line numbers, or quotes.
11. **Safety.** Dangerous or privileged demonstrations run only inside temp directories, containers, or QEMU. Never touch real block devices, never require root for the test suite, never run kernel code outside QEMU, never leave background processes running, guard destructive tests with an explicit sandbox check that aborts if the environment is not the expected temp directory, and cap resource use (`ulimit`, timeouts) in every test that could fork-bomb, fill the disk, or exhaust memory.

# WORKFLOW (follow strictly)

1. Run the environment-limit probe (Verification Model item 7) first. Record all findings in `PROGRESS.md`. Try to install missing tools (gcc, clang, gdb, valgrind, strace, ltrace, perf, rr, qemu, nasm, cmake, rustup toolchain and components `miri`/`clippy`/`rustfmt`, `cargo-fuzz`, `honggfuzz`/AFL++, `mermaid-cli`) and record what succeeded.
2. Create `COURSE_PLAN.md` and `STYLE.md` (conventions, callouts, diagram standards, the depth contract with per-chapter floors, the evidence format, naming and layout, the C and Rust style guides, the `SAFETY:` comment convention, the architecture decision). Then continue immediately if autonomous mode is enabled; otherwise STOP and wait for my approval.
3. Build shared infrastructure first and freeze its interface before chapter work begins: the build system (Makefiles and a Cargo workspace), the sanitizer matrix runner, the evidence generator and checker, the measurement-lab harness, the mutation fuzzer, the fault-injecting `vfs` shim, the test harness helpers, and all `scripts/`.
4. Write ONE chapter per unit, in order. For each unit: prose, labs, evidence generation, solutions, exercises, calc/measurement files; run the full verification; audit against the template, matrix and depth contract; fix; update `COURSE_PLAN.md` and `PROGRESS.md`; commit.
5. Never mark a checklist item done unless the verifying command ran and you saw real output. Never report skipped tests as passed.
6. Do not skip, shorten, or summarize with "etc." or "and so on". Write every section in full.
7. If a chapter passes the scripts but reads thin on re-reading, it is not done. Re-read each chapter as a skeptical senior engineer and ask of every paragraph: "Did this explain the mechanism, or just name it?" Fix every "just named" paragraph.

# REPOSITORY STRUCTURE

```
systems-masterclass/
├── README.md                  # Intro, prerequisites, roadmap, hours per chapter, skills checklist
├── COURSE_PLAN.md
├── STYLE.md
├── PROGRESS.md                # Handoff file for new sessions
├── VERIFY_LOCALLY.md          # Exact commands for checks blocked in this environment
├── GLOSSARY.md
├── SOURCES.md
├── ENVIRONMENT.md             # Result of the environment-limit probe
├── scripts/
│   ├── verify.sh              # runs every check, including the sanitizer matrix
│   ├── check-depth.py
│   ├── check-evidence.py
│   ├── check-structure.sh
│   ├── check-links.sh
│   ├── check-diagrams.sh
│   └── run-sanitizers.sh
├── infra/                     # shared: vfs fault-injection shim, mutation fuzzer, test harness, measurement harness
├── chapters/
│   ├── part1-machine-and-c/
│   ├── part2-os-foundations/
│   ├── part3-linux-systems/
│   ├── part4-rust-systems/
│   ├── part5-building-systems/
│   └── part6-performance-security-capstone/
├── evidence/
│   └── chNN/                  # gen.sh and captured artifacts with environment headers
├── labs/
│   └── chNN-<name>/           # README, starter code, tests, expected-output.txt (deterministic) or measurement spec
├── solutions/
│   └── chNN/                  # examples/, tasks/, project/ (matches the specified tree exactly)
├── exercises/
│   └── chNN/                  # exercise statements; model answers in separate files
├── projects/
│   └── chNN-<name>/           # learner workspace: spec README + starter code
└── capstone/
    └── basalt/
```

# REQUIRED TEMPLATE FOR EVERY CHAPTER

1. **Title and Overview**: what it covers and why it matters in real systems work.
2. **Learning Objectives**: 6-10 bullets ("After this chapter you can...") phrased as observable abilities.
3. **Prerequisites**: exact earlier chapters and what the learner must already be able to do.
4. **Concept sections**, each with: plain-language explanation; mental-model diagram; "Descending the stack"; "Why it was designed this way"; numbers derived or measured; the experiment with captured output; the failure reproduction with tool output; edge cases and what the specification says; "Common misconceptions"; "Idiomatic and defensive practice"; and, for theory-matrix topics, all eight matrix elements.
5. **Mid-chapter Tasks** (at least 5, placed BETWEEN concept sections, not bunched at the end). Types vary: predict the output or the disassembly, find the bug with the right tool, build a minimal version, instrument and measure, fix the race, read this trace and diagnose. Each has: title, description, requirements, example I/O or expected evidence, hint, difficulty (Easy/Medium/Hard). Reference solutions live in `solutions/` and are linked, not inlined.
6. **Read the real thing**: specification sections, man pages, or open-source code to read, with reading questions.
7. **Chapter Project**: applies this chapter AND earlier ones (see the project spec).
8. **Recap**: 8-12 key takeaways.
9. **Self-check quiz**: 8 questions including at least two "predict what happens / what the tool will show" and one numeric derivation, answers in a collapsed `<details>` block.
10. **Interview corner**: 12+ questions with model answers (collapsed).
11. **Further reading**: exact sources from `SOURCES.md`.

# REQUIRED SPEC FOR EVERY PROJECT (chapter projects and capstone)

- **Overview and learning goals** (which concepts from which chapters it exercises)
- **Functional requirements** (numbered, testable)
- **Non-functional requirements**: sanitizer-clean (list the sanitizers), zero compiler warnings, resource limits, error-handling policy (every syscall return value checked), no undefined behavior, documented invariants, performance targets where relevant
- **Interface contract**: public headers or Rust APIs with signatures, ownership rules (who allocates, who frees), thread-safety guarantees, error codes
- **File structure**: a full tree including build files, headers, sources, tests, fixtures, fuzz harnesses, docs, and scripts
- **File-by-file description**: for EVERY file, its responsibility, the functions/types it must define (signatures with argument ownership and return/error contract), the invariants it maintains, and what it must NOT contain
- **Step-by-step build guide**: ordered milestones with hints, expected intermediate evidence, and debugging prompts, not full solutions
- **Test plan**: unit tests, property/differential tests, failure and fault injection, adversarial inputs, sanitizer runs, fuzz targets
- **Acceptance criteria**: exact commands and expected output; tests that must pass; evidence artifacts the learner must produce (for example a `strace` summary, a flame graph, a `valgrind` clean report)
- **Scoring rubric**: criteria (correctness, memory safety, error handling, concurrency correctness, durability/robustness, performance understanding, code clarity, documentation) with levels (missing / partial / solid / excellent)
- **Self-review checklist**: questions the learner asks of their own code ("what if `write` returns less than requested?", "what if the process is killed here?", "who owns this pointer?")
- **Stretch goals**: 2-3 harder variants
- A reference solution in `solutions/` matching the described tree exactly.

# CURRICULUM (cover all of this, in this order; split chapters if too large; the plan fixes hours and word floors per chapter)

## Part I: The Machine and C

0. **Setup, Environment and How to Learn Systems**: Linux, containers vs VMs and what each hides, the toolchain (gcc, clang, make, gdb, valgrind, strace, perf, objdump, readelf, nm, qemu), the environment-limit probe and its meaning, reading man pages (sections and conventions), reading specifications, the evidence habit, how this course's labs, measurement labs and sanitizer matrix work, the `SAFETY:` and invariant-comment conventions.
1. **Data Representation**: integers, two's complement, bit tricks, floating point at the bit level (full decode lab), endianness, alignment and layout, fixed-point and money. Heavy on derivations and bit-level labs.
2. **The Machine Model**: x86-64 architecture, registers, flags, addressing modes, instruction encoding awareness, the pipeline and out-of-order execution, branch prediction lab, the cache hierarchy and geometry math, coherence and false sharing, the TLB, hardware memory models and litmus tests (runnable harness), speculative execution awareness.
3. **C I: Objects, Pointers, Arrays and Strings**: the abstract machine, storage duration and lifetime, pointers and arithmetic, array decay, strings and their failure modes, `const`/`restrict`/`volatile`/alignment, structs, unions, function pointers, `static` and linkage, designing safe C APIs (ownership conventions, error-return patterns, opaque types).
4. **C II: Undefined Behavior, Conversions and Sanitizers**: the UB catalog with a reproducing lab per entry, how compilers exploit UB (disassembly evidence), integer promotion and conversions, strict aliasing and provenance, sequence points, and an in-depth treatment of how each sanitizer and Valgrind work and what they miss. Build a tiny shadow-memory checker as a lab.
5. **From Source to Process**: the compilation pipeline, ELF in depth, symbols and relocations, static and dynamic linking, PLT/GOT and lazy binding lab, loader and `ld.so`, `LD_PRELOAD` interposition, PIE/ASLR, `execve` and the initial process image, `_start` to `main` to `exit`, writing a minimal static binary with no libc (raw syscalls in assembly), and an ELF reader tool built by the learner.
6. **Calling Conventions, Stack Frames and Assembly**: System V AMD64 ABI, frames and unwinding, reading `-O0` vs `-O2` output, writing assembly functions in both directions with C, varargs, `setjmp`/`longjmp`, stack overflows and guard pages, `gdb` fundamentals including `x/`, `info frame`, and disassembly stepping. A tiny disassembler for a subset of x86-64 as a stretch.
7. **Memory Allocation**: `brk` and `mmap`, build a bump allocator, a free-list allocator with coalescing and boundary tags, size-class and slab allocators, an arena API, thread-caching concepts, fragmentation measurement, how glibc and ASan's allocator are organized, allocator debugging (redzones, canaries, quarantine). Project: a `malloc` implementation passing a stress and differential test suite and usable via `LD_PRELOAD` against real programs.
8. **Data Structures for Systems**: dynamic arrays, open-addressing and Robin Hood hash tables, intrusive lists and `container_of`, ring buffers (SPSC), arenas and pools, bitsets, skip lists, B-tree basics, cache-conscious layout (AoS vs SoA, measured), hashing and hash-flooding resistance, Bloom filters. Project: a library of these with property tests and benchmarks.

## Part II: Operating System Foundations

9. **Processes and Scheduling**: the process abstraction, context switching (with a user-space `swapcontext`/assembly demonstration), process states, scheduling algorithms with a simulator lab, Linux scheduling concepts, priorities, affinity, priority inversion, measuring context-switch cost.
10. **Virtual Memory**: address translation derived, four-level page tables, build a page-table walker (simulated MMU plus verification against `/proc/self/pagemap` where permitted), page faults and COW demonstrated with `/proc` and `perf`/counters where possible, `mmap` in depth, `mprotect` and guard pages, overcommit and the OOM killer, huge pages, memory accounting in `/proc` (RSS/PSS/VSZ).
11. **Traps, Interrupts and System Calls**: privilege levels, the `syscall` path, interrupts vs exceptions, the IDT conceptually, kernel entry/exit, vDSO, measured syscall cost, `errno` and restartable syscalls, `seccomp` introduction as a lens on the syscall boundary.
12. **Concurrency Foundations**: races demonstrated and detected (TSan), build a spinlock, a futex-based mutex, condition variables and the lost-wakeup bug, semaphores, reader-writer locks, deadlock detection, lock ordering, priority inversion, lock convoys, a bounded blocking queue.
13. **File Systems and Storage Theory**: VFS, inodes, dentries, file descriptors vs open file descriptions, the page cache and writeback, journaling modes, COW file systems awareness, block layer, torn writes, SSD/NVMe flush semantics, the precise durability guarantees (and non-guarantees) of each primitive, a mini file-system-image reader/writer (a simplified ext-like format) as the project.
14. **I/O, Devices and Interrupt-Driven Design**: blocking vs non-blocking vs async I/O, DMA and rings, polling vs interrupts, device drivers conceptually, NVMe queue model as an example of the ring pattern, how the page cache and `readahead` change I/O behavior (measured).

## Part III: Linux Systems Programming

15. **The Syscall Interface and Robust I/O**: libc wrappers, `errno`, partial reads/writes, `EINTR`, `strace` fluency, `O_CLOEXEC`, file descriptor discipline and leak detection, a `cat`/`cp`/`tee` family with correctness under hostile conditions (signals, short writes, `ENOSPC`).
16. **Processes, Pipes and Signals in Practice**: fork/exec/wait, descriptors across `exec`, pipes and their atomicity, job control, sessions and controlling terminals, signals in depth with async-signal-safety, `signalfd` and self-pipe, `/proc`, introductory namespaces and cgroups lab. Project: a shell with pipelines, redirection, job control, and a test suite driven by a pty harness.
17. **Files, Durability and Crash Consistency**: `fsync`/`fdatasync`/`O_DSYNC`/`O_DIRECT`, directory fsync, atomic rename patterns, `mmap` I/O hazards, file locking (`flock`, `fcntl` OFD locks), write-ahead logging introduced, the fault-injecting `vfs` shim used to find a crash bug in a naive "write temp then rename" implementation (and to show the fix). Project: a crash-safe atomic-file-update library plus a tiny durable log with exhaustive crash-point tests.
18. **IPC**: pipes, FIFOs, shared memory with synchronization, `memfd`, Unix domain sockets with `SCM_RIGHTS`, `eventfd`/`timerfd`, a shared-memory SPSC/MPSC ring across processes, measured IPC latency/throughput comparisons.
19. **Sockets and TCP Programming**: sockets API, TCP state machine as observed (`ss`, `tcpdump` or pcap capture where available), listen backlog, buffers, Nagle, `SO_REUSEPORT`, partial writes and backpressure, UDP, MTU awareness, building a robust blocking client/server and breaking it with slow and malicious clients.
20. **Event-Driven Servers**: `poll`, `epoll` (level and edge, with the classic edge-trigger bugs reproduced), reactor design, per-connection state machines, timers (heap and timerfd), backpressure and write buffering, graceful shutdown, `io_uring` (rings, SQEs/CQEs, memory ordering on the rings; run if permitted, else unverified), thread-per-core with `SO_REUSEPORT`. Project: a high-concurrency epoll server (HTTP/1.1 subset or a binary echo-plus protocol) tested against thousands of simulated connections within the sandbox's `ulimit`, with slow-client and malformed-input tests.
21. **Threads, Atomics and Lock-Free Programming**: pthreads, thread pools, TLS, the C11 memory model, litmus tests, CAS loops, building a lock-free stack and a Michael-Scott queue and demonstrating the ABA problem, safe reclamation via epochs, false sharing mitigation, when lock-free is the wrong answer. All verified with TSan and stress tests; a model-checked variant in Rust with `loom` in Part IV.

## Part IV: Rust for Systems

22. **Rust Ownership for C Programmers**: map every Part I bug class (use-after-free, double free, iterator invalidation, data race, dangling pointer) to the Rust rule that rules it out, with the compiler's actual error text captured; move semantics, borrowing, lifetimes, `Drop` and RAII compared to C cleanup patterns; the cost of abstractions measured against C.
23. **Unsafe Rust, Layout and FFI**: the unsafe contract and soundness, raw pointers, `MaybeUninit`, `UnsafeCell`, variance and `PhantomData`, drop check, panic safety, `repr(C)`, FFI both ways, aliasing models via Miri (reproduce and fix an aliasing violation), writing a sound unsafe data structure (a linked list or arena) with documented invariants. Project: reimplement the Part I allocator and hash table in Rust with a safe public API, tested with Miri and differential tests against the C versions via FFI.
24. **Concurrency and Atomics in Rust**: `Send`/`Sync` from first principles, atomics and orderings, build `Mutex` (futex-backed), `Arc`, a channel, a spinlock and a lock-free queue, verify with `loom`, compare with `crossbeam` designs. Project: a concurrent queue and a small thread pool, loom-verified.
25. **`no_std` and Bare Metal**: `core`/`alloc`/`std`, panic handlers, custom allocators, linker scripts, entry without `main`, volatile MMIO wrappers, a first bare-metal program run in QEMU (serial output asserted by tests; mark unverified if QEMU is unavailable).

## Part V: Building Real Systems

26. **An Interpreter and Virtual Machine**: lexer, Pratt parser, bytecode compiler, stack VM with computed-goto dispatch (and a switch version for comparison), value representation (tagged pointers/NaN-boxing), closures and upvalues, a mark-and-sweep garbage collector then a copying one, fuzzed parser, conformance test suite, benchmark comparisons. Project: a complete small language implementation in C, with the GC verified under ASan and a stress GC mode that collects on every allocation.
27. **A User-Space Network Stack**: Ethernet, ARP, IPv4, ICMP echo, UDP, and a TCP implementation (handshake, sequence numbers, retransmission timers, sliding window, flow control, simple congestion control), a simulated lossy/reordering link as the primary test substrate, pcap fixture replay and generation, differential testing against the Linux kernel's behavior where a TAP device or namespaces are available (else unverified), fuzzed packet parsers. Project: the stack, a `ping` and an echo server on top of it.
28. **A Kernel**: toolchain and boot decision (record in an ADR, justify, and respect the offline constraints discovered in the environment probe), boot to long mode, serial and VGA/framebuffer output, GDT/IDT/TSS, exception and interrupt handlers, timer-driven preemptive scheduler, physical frame allocator, paging and kernel heap, a user-mode transition with syscalls, an ELF loader for user programs, a simple in-memory then block-backed file system. All integration tests run under QEMU with serial-captured assertions and timeouts; if QEMU is unavailable the kernel is written and build-verified only, and all behavioral claims are marked unverified. External reading list for a complementary course (for example MIT's xv6 materials and the osdev wiki) is cited but nothing is vendored.
29. **A Green-Thread Runtime**: context switching in assembly, stackful coroutines with guard pages, a cooperative scheduler, integration with `epoll`, timers, a work-stealing scheduler design (and a working single-thread-per-core implementation), connection of the design to async/await state machines in Rust. Project: a runtime plus a TCP echo benchmark against the plain epoll server.
30. **Embedded Systems**: memory-mapped I/O, startup code and vector tables, linker scripts, interrupts, timers and UART, real-time and priority constraints, an emulated microcontroller target in QEMU (for example a Cortex-M machine) running firmware in Rust or C with serial-asserted tests; unverified if the emulator target is unavailable.

## Part VI: Performance, Debugging, Correctness, Security and the Capstone

31. **Performance Engineering**: the measurement method, benchmarking statistics and harness, `perf` (counters, sampling, flame graphs where permitted), cache and branch analysis, false sharing and alignment effects, allocator and syscall overhead, batching and zero-copy, compiler flags (`-O2`/`-O3`/LTO/PGO awareness), a worked end-to-end optimization of a deliberately slow program with each step justified by evidence.
32. **Debugging Mastery**: `gdb` scripting with Python, watchpoints, core dumps and post-mortem, `rr` replay where available, `strace`/`ltrace`/`valgrind` workflows, reading a corrupted-heap crash from a core file, debugging optimized code, debugging a hung process and a deadlock, debugging in QEMU with the gdbstub, a "bug museum" of 20 realistic broken programs to diagnose, each with the expected tool trail in the model answer.
33. **Correctness Engineering: Sanitizers, Fuzzing and Crash Testing**: how each tool works internally, writing fuzz harnesses (libFuzzer/AFL++ and the course fuzzer), structure-aware fuzzing, corpus and dictionary management, property-based and differential testing, static analysis, building a crash-consistency tester over the `vfs` shim, `loom`/model checking awareness, designing for testability.
34. **Defensive Security for Systems Programmers**: memory-safety bug classes, how mitigations work (canaries, NX, ASLR, PIE, RELRO, CFI/shadow stack awareness) with `checksec`-style inspection built by the learner, safe demonstrations on toy targets, format-string and integer-overflow chains (conceptual and toy), TOCTOU and `setuid` hazards, `seccomp` sandboxing of the epoll server, capabilities and privilege separation, secure coding checklists, how Rust changes (and does not change) the picture.
35. **Capstone: Basalt**: see below.
36. **Career and Interview Playbook for Systems Roles**: what systems interviews test, a catalog of 40 practice problems with key points (outlines only: implement an LRU cache and a thread-safe queue, explain what happens on `fork`, debug a segfault from a core, design a log-structured store, reason about memory ordering, write an allocator on a whiteboard), a portfolio guide, and levelling.

## Chapter project progression (escalating)

Bit-level float inspector and bit-twiddling library -> cache-geometry and memory-latency probe -> safe string and buffer library -> ELF reader -> assembly routines callable from C -> `malloc` -> systems data-structure library -> scheduler simulator -> page-table walker -> spinlock/mutex/queue library -> mini file-system tool -> `cat`/`cp` family -> shell -> crash-safe atomic file and durable log -> shared-memory ring -> robust TCP client/server -> epoll server -> lock-free structures -> Rust allocator and hash table with FFI differential tests -> loom-verified concurrent queue -> bare-metal hello -> bytecode VM and language -> TCP/IP stack -> kernel -> green-thread runtime -> embedded firmware -> optimization case study -> debugging bug museum -> fuzzing and crash-consistency harnesses -> sandboxed server -> Basalt.

# CAPSTONE: BASALT (a durable key-value store and network server)

Specify and implement a production-style storage engine and server following the project template. It combines files and durability, concurrency, sockets and event loops, parsing and fuzzing, performance work, and security hardening.

**Decisions already made (do not reopen)**
- Storage engine and server in C17 (gcc and clang, full sanitizer matrix). A **protocol codec crate in Rust** with a C-callable FFI, used for differential testing and fuzzing against the C parser, and linked into a client library to demonstrate the safe/unsafe boundary.
- LSM-tree design: write-ahead log, skip-list memtable, immutable memtable flush to sorted-string tables, a manifest/version set with atomic update by rename plus directory `fsync`, size-tiered compaction, tombstones, block-based SSTables with per-block checksums, index block, Bloom filter, footer with magic and checksum, and a block cache.
- All file access goes through the `vfs` interface (real backend and the fault-injecting backend) so crash behavior is testable exhaustively.
- Single writer thread with a group-commit queue; concurrent readers via sequence-number snapshots; background flush and compaction threads. Document the locking and memory-ordering design and verify it under TSan.
- Durability modes with exact, documented semantics: `always` (fsync before acknowledging, group-committed), `interval` (fsync at a bounded interval; documents the loss window), `never` (OS decides; documents it). Acknowledged writes in `always` mode must survive every enumerated crash point.
- Network server: single-process epoll reactor with an optional multi-reactor mode via `SO_REUSEPORT`, `timerfd`-based idle timeouts, `signalfd` graceful shutdown, bounded per-connection buffers with backpressure, a maximum-connections limit, request pipelining, and a length-prefixed binary protocol (magic, version, opcode, request id, payload length, payload; checksum optional). Commands: `PING`, `GET`, `PUT`, `DELETE`, `SCAN` (range with limit and pagination token), `BATCH`, `STATS`, `FLUSH`.
- No external dependencies beyond libc, pthreads, and the Rust standard library for the codec; CRC32C implemented in-house (with a hardware-accelerated path guarded by runtime CPU detection and a portable fallback, differential-tested against each other).
- No root required for tests; `io_uring` is an optional experimental I/O backend, never required.

**Required components and files** (the spec must give the full tree and a file-by-file description with function signatures, ownership rules, invariants, and exclusions for EVERY file): `vfs` (real, fault-injecting), `crc32c`, `arena` and allocator layer, `skiplist`, `wal` (record format with length, CRC, sequence number, type; torn-write detection; recovery that stops at the first invalid record and truncates), `memtable`, `sstable` (writer, reader, iterator, block cache, Bloom), `manifest`, `compaction`, `db` (open, recover, get, put, delete, scan, batch, close, stats), `protocol` (C parser and encoder), the Rust `basalt-codec` crate, `server` (reactor, connection state machine, timers, buffers), `client` library and CLI, a load generator with latency histograms that avoids coordinated omission, and the test, fuzz, and benchmark harnesses.

**Capstone verification (all must be implemented and run)**
1. Unit tests for every module; property tests comparing the database against a trivially correct in-memory model under random operation sequences (including restarts).
2. **Exhaustive crash-point tests** over the `vfs` shim for small workloads, and seeded random crash-point and torn-write tests for large ones, asserting: no acknowledged-durable write lost in `always` mode, no phantom or corrupted values, recovery is idempotent (recover twice, same state), the manifest is never observed half-updated, and old files are garbage-collected safely. Include at least three **deliberately broken variants** (missing directory fsync, missing WAL sync before ack, non-atomic manifest update) that the crash tests must catch, proving the tester works.
3. Real `SIGKILL` tests at random points (documented as not simulating power loss).
4. Checksum corruption tests: inject bit flips into WAL records, SSTable blocks and the manifest, and assert detection with a clear error rather than silent corruption.
5. Concurrency tests under TSan and stress mode: concurrent readers with writer, flush and compaction in flight; snapshot isolation properties verified.
6. Protocol conformance tests, a fuzzing campaign on the C parser and the Rust codec with committed corpora, and differential fuzzing between them (any disagreement is a failure).
7. Server robustness tests: slow-loris clients, partial frames byte by byte, oversized length fields, connection floods up to the sandbox's limit (document the limit used), clients that stop reading (backpressure verified), abrupt resets, pipelined bursts, graceful shutdown while requests are in flight.
8. Resource tests: no descriptor leaks (check `/proc/self/fd` across runs), bounded memory under sustained load, no growth after steady state (ASan leak check and an RSS time series).
9. Benchmarks with a documented methodology: YCSB-style mixed workloads (read-heavy, write-heavy, scan), closed-loop and open-loop load, latency percentiles via histogram, throughput, write amplification and space amplification measured from the engine's own counters, durability-mode comparison. Report real numbers from real runs with full environment details, and an analysis of the bottleneck with a profile (flame graph where `perf` is permitted; otherwise sampling by other means or marked unverified). Include at least three evidence-backed optimizations, each with before/after numbers.
10. Security hardening: build with hardening flags (document each and verify with the learner-built `checksec`-style tool), a `seccomp` allowlist for the server process with a test that a forbidden syscall is blocked, input limits everywhere, and a threat model.
11. Documentation: a design document (architecture, on-disk formats with byte-level diagrams, invariants, locking and memory-ordering rationale), a **durability contract** document stating precisely what is and is not guaranteed in each mode and why, at least 12 ADRs (skip list vs B-tree memtable, compaction strategy, WAL framing, checksum choice, fsync policy and group commit, manifest update protocol, block size, cache design, reactor model, protocol framing, Rust codec boundary, sandboxing approach), a threat model, an operations runbook (monitoring counters, recovery procedures, disk-full behavior, capacity planning), Mermaid diagrams (architecture, write path, read path, recovery, flush/compaction, connection state machine, crash-test flow).

The capstone spec must include at least 16 milestones (vfs and fault shim; checksums and CRC32C; arena and skip list; WAL with recovery; memtable and the in-memory model tests; SSTable writer/reader; Bloom filter and block cache; manifest and atomic version updates; flush; compaction; the `db` API and snapshots; protocol and Rust codec; epoll server; client and load generator; crash, fuzz and chaos suites; hardening, benchmarks, profiling and documentation; final quality gate), mid-capstone tasks (derive the write-amplification of the chosen compaction policy; analyze the exact crash points of the manifest update; a memory-ordering review of the snapshot mechanism; a backpressure failure timeline; a code review of a deliberately flawed WAL implementation), a mock design review written from the viewpoint of a skeptical storage-engine maintainer listing the weakest assumptions, and a final acceptance checklist with the command that proves each item.

# SWARM / PARALLEL EXECUTION (only if your environment supports it)

Use sub-agents or parallel tasks if available; otherwise run sequentially. Never claim parallel work that did not happen. The Coordinator alone owns `COURSE_PLAN.md`, `PROGRESS.md`, `README.md`, `STYLE.md`, `GLOSSARY.md`, `SOURCES.md`, `ENVIRONMENT.md`, `VERIFY_LOCALLY.md`, `infra/`, and `scripts/`, and freezes `infra/` interfaces before any chapter worker starts. Each chapter worker writes only inside its own unit's paths (`chapters/.../NN-*`, `evidence/chNN/`, `labs/chNN-*`, `solutions/chNN/`, `exercises/chNN/`, `projects/chNN-*`) and files issue notes for anything it finds elsewhere. Work in waves by part, with Part V tracks and capstone modules parallelizable once the shared interfaces are frozen. A **Verifier** runs the full scripts and sanitizer matrix on each worker's output and sends failures back. A **Depth auditor** re-reads each chapter as a skeptical senior engineer against the Depth Contract and lists every paragraph that names a mechanism without explaining it. An **Evidence auditor** checks that every internals claim has a captured artifact. A **Source auditor** checks every factual claim about hardware, kernels, standards and history against `SOURCES.md` or a verify flag. A **Consistency editor** runs last (terminology, forward references, glossary links, version numbers, ABI and architecture statements, callout formats).

# WRITING STYLE AND QUALITY RULES

- Teach from first principles, in the order: motivation, mental model, mechanism, evidence, failure, fix, then the idiomatic practice. Show the naive or broken version first, then why it fails (with tool output), then the robust version.
- Write like a textbook author who respects the reader: complete explanations, precise terminology (define each term once in `GLOSSARY.md` and link), careful distinction between what the standard guarantees, what the implementation does, and what usually happens.
- Use callouts: `> **Tip**`, `> **Warning**`, `> **Rule of Thumb**`, `> **Interview Question**`, `> **Under the Hood**`, `> **Spec Says**` (paraphrase, never long quotes), `> **Real-World Failure**` (only for incidents you can cite).
- Every code block specifies its language (` ```c `, ` ```rust `, ` ```asm `, ` ```bash `, ` ```console `, ` ```text `, ` ```mermaid `, ` ```gdb `). Show prompts as `$` only in `console` blocks. Every program that prints output has its expected output stored and checked. Every assembly excerpt states compiler, version, flags and architecture.
- Use realistic scenarios (log servers, key-value stores, packet processors, job schedulers) rather than `foo/bar`.
- Cover the real mistakes juniors make: ignoring return values, assuming `read`/`write` transfer everything, forgetting `O_CLOEXEC`, calling unsafe functions in signal handlers, trusting `strlen` and `strcpy`, mixing signed and unsigned, off-by-one in buffers, uninitialized memory, returning pointers to locals, `realloc` leaks and pointer invalidation, using `volatile` for threading, double-checked locking without atomics, assuming `fsync` on a file persists its directory entry, assuming `rename` is durable without a directory fsync, believing `SIGKILL` tests prove power-loss safety, edge-triggered epoll without draining, blocking calls in a reactor thread, unbounded buffers, forgetting `SIGPIPE`, benchmarks the compiler optimized away, measuring with a noisy machine, and using `unsafe` Rust without writing down the invariant.
- Never invent output, numbers, flags, syscalls, struct layouts, offsets, kernel functions, file paths, page numbers or quotes. Run it, read the manual page, or cite a verified source.
- Never reproduce long passages from books, manuals or code; paraphrase and cite. Do not vendor third-party source unless its license permits it and attribution is included.

# DEFINITION OF DONE

- All files in the repository structure exist and are fully written; there are no placeholders.
- Every chapter follows the template and meets its depth floor and required-element counts; every theory-matrix topic has all eight elements; every project follows the project spec with its reference solution matching the specified tree exactly.
- `scripts/verify.sh` passes from a clean state: builds with gcc and clang with zero warnings; the full sanitizer matrix (ASan+UBSan, TSan, MSan where applicable) passes; Valgrind passes where installed; Rust fmt, clippy, tests and Miri (where installable) pass; every expected-output diff passes; `check-evidence.py`, `check-depth.py`, `check-structure.sh`, `check-links.sh`, and `check-diagrams.sh` pass; measurement labs pass 5 consecutive runs; smoke fuzzing finds no new crashes; crash-consistency suites pass and their broken variants are caught. Anything environment-blocked is explicitly marked "unverified in this environment" and listed in `VERIFY_LOCALLY.md` with exact commands.
- The Basalt capstone passes its entire verification suite (crash, corruption, concurrency, protocol, robustness, resource, differential-fuzz) at least 5 consecutive times.
- `SOURCES.md` covers every cited claim; `GLOSSARY.md` defines every term; `ENVIRONMENT.md` documents what was and was not verifiable.
- `README.md` contains a learning roadmap, estimated hours per chapter, prerequisites, the architecture and toolchain versions, a skills checklist describing junior-to-mid systems competency, a theory self-assessment (a "can you explain X, and prove it with a tool" list drawn from the Theory Coverage Matrix), and a 24-week study plan.

Begin with the environment-limit probe now, then write `COURSE_PLAN.md` and `STYLE.md`.
