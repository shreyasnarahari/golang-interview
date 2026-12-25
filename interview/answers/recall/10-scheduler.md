# The scheduler: answers

### 10.01

**G** is a goroutine — a unit of work holding a stack, instruction pointer, and register state; **M** is a machine, an OS thread that actually executes code; **P** is a logical processor — a scheduling context that holds a local run queue of Gs. An M must hold a P to run Go code, so at most `GOMAXPROCS` goroutines execute simultaneously. The model decouples "how many things want to run" (Gs, unbounded) from "how many can run in parallel" (Ps).

**Then ask:** What is the default value of `GOMAXPROCS`? What happens to a P when its goroutine blocks in a syscall?

### 10.02

`GOMAXPROCS` sets the number of Ps — the maximum number of goroutines executing simultaneously. It defaults to `runtime.NumCPU()` (logical CPUs). Since Go 1.25 on Linux, the default also respects the cgroup CPU bandwidth limit and is periodically re-evaluated if the quota changes, so container CPU limits now mostly "just work"; `uber-go/automaxprocs` is largely obsolete. You can override it with the `GOMAXPROCS` env var or `runtime.GOMAXPROCS(n)`, which returns the previous value.

**Then ask:** Why would you ever set GOMAXPROCS lower than the core count? What happened in containers before Go 1.25?

### 10.03

Two mechanisms. (1) **Cooperative preemption**: at function-entry stack-growth checks the runtime can suspend a goroutine — loops with no function calls used to be uninterruptible. (2) **Asynchronous preemption (Go 1.14+)**: `sysmon` flags any goroutine running longer than 10 ms, and the runtime sends `SIGURG` to its M; the signal handler suspends the goroutine at a safe point so another G can run. So since Go 1.14, even `for {}` loops are preemptible.

**Then ask:** Why was `SIGURG` chosen over other signals? What problems existed before Go 1.14 (GC stop-the-world stalls, goroutine starvation)?

### 10.04

On entry to a potentially blocking syscall, the goroutine's M is dissociated from its P (`entersyscall`). If the syscall blocks, `sysmon` notices (after at least 20 µs **[implementation, Go 1.27]**) and *retakes* the P, handing it to another M (spinning or newly spawned) so the P's remaining goroutines keep running. When the syscall returns, the original M tries to reacquire a P; if none is free, the goroutine is parked on the global run queue and the M goes to sleep. Note: network I/O usually doesn't hit this path at all — it uses the non-blocking netpoller instead.

**Then ask:** Why does heavy cgo/disk I/O inflate the OS thread count? What is the netpoller and which file descriptors does it cover?

### 10.05

In `runtime.schedule()` / `findRunnable()`: (1) every 61st scheduling tick, check the **global run queue** first to avoid GRQ starvation; (2) the P's `runnext` slot; (3) the P's local run queue; (4) the global run queue; (5) the **netpoller** for ready network goroutines; (6) **work stealing** — pick a random victim P and steal half its local queue. If still nothing, the M blocks (or spins briefly first).

**Then ask:** Why check the global queue only every 61 ticks instead of every time? Why steal half the victim's queue rather than one goroutine?

### 10.06

`sysmon` is a dedicated M that runs **without a P**, waking periodically (starting ~20 µs, backing off to ~10 ms when idle). It: retakes Ps from Ms stuck in blocking syscalls; forces preemption of goroutines running longer than 10 ms; runs the netpoller if it's been starved; forces GC if none has run for ~2 minutes; and scavenges unused heap memory back to the OS.

**Then ask:** Why must sysmon run without a P? What breaks if sysmon's preemption didn't exist in a server with one CPU-bound goroutine?

### 10.07

`runnext` is a 1-element high-priority slot on each P, checked before the local run queue. When a running goroutine G1 readies G2 (`go` statement, channel unblock), G2 lands in the P's `runnext`; if the slot is occupied, the evicted goroutine is pushed to the **tail of the local run queue**. Rationale: producer/consumer pairs often communicate next, so running G2 immediately preserves cache locality of the data G1 just touched. Trade-off: a ping-pong pair of goroutines (e.g., an unbuffered-channel rendezvous) can hog a P through `runnext`, starving the local queue. The runtime's guard is subtle: a `runnext` goroutine *inherits the current time slice* (`inheritTime` in `runqget`), so the pair still accumulates runtime on that slice and `sysmon`'s 10 ms preemption eventually breaks them up — and where `sysmon` doesn't exist (`haveSysmon == 0`, e.g., some ports), the runtime refuses to use `runnext` at all.

**Then ask:** Why does the evicted occupant go to the tail of the local queue rather than the global queue? How does `runnext` interact with work stealing?

### 10.08

Each P's local run queue is a fixed ring buffer of 256 entries (`runq [256]guintptr`). When `runqput` finds it full, it moves **the first half of the local queue plus the new goroutine** to the global run queue (`runqputslow`). **[implementation, Go 1.27]** The first half has waited longest; the second half stays local. Overflow is therefore amortized, not per-goroutine. The global queue is unbounded (a linked list) but contended — every access takes `sched.lock`, which is why the scheduler only consults it after local queues and why the 61-tick fairness check exists.

**Then ask:** Why move half the queue instead of just the one new goroutine? Why is the 256-entry fixed size preferable to a growable slice?

### 10.09

`SIGURG` is chosen because it is generated by default in ordinary programs (out-of-band socket data) yet almost never has a meaningful user handler, so stealing it doesn't break real applications — and unlike `SIGKILL`-adjacent choices it can be delivered spuriously without harm. A **safe point** is a program location where the goroutine's stack and registers are fully described by the compiler's stack maps, so the goroutine can be suspended, its stack scanned precisely by the GC, and resumed later. The signal handler (`asyncPreempt`) pushes an async preemption call only if the interrupted PC is at such a point; in tight assembly or runtime-critical sections the preemption is deferred.

**Then ask:** What happens if a goroutine is interrupted in a non-safe-point region like a write barrier? How does this differ from the cooperative stack-guard mechanism?

### 10.10

`runtime.GOMAXPROCS(n)` triggers `procresize`, which **stops the world**, allocates or destroys P structures, redistributes runnable goroutines from destroyed Ps onto the global queue, then restarts. Frequent changes cause latency blips and destroy locality (goroutines lose their cache-warm P). Idle Ps aren't free either: each P owns scheduler state (mcache, timers, run queue), so wildly oversized values waste memory, and undersized values leave CPU idle. In containers, prefer the Go 1.25+ cgroup-aware default rather than calling it at all.

**Then ask:** Why might a service deliberately pin GOMAXPROCS below the core count (e.g., leaving headroom for GC or cgo threads)? What happens to goroutines on a P that gets destroyed?

### 10.11

Check the effective `GOMAXPROCS`. Before Go 1.25, the runtime defaulted to the **node's** 64 logical CPUs, ignoring the cgroup CPU quota — so 64 Ps fought over 2 cores of bandwidth, causing throttling stalls of up to the 100 ms CFS quota period and brutal p99 spikes. Fixes: upgrade to Go 1.25+ (the default is now cgroup-aware and re-evaluates if the limit changes), set `GOMAXPROCS` env explicitly, or use `uber-go/automaxprocs` on older toolchains. Also verify the app isn't spawning far more OS threads than expected via cgo/file I/O, and confirm with `runtime/metrics` (`/sched/gomaxprocs:threads`).

**Then ask:** Why not just set the pod's CPU *requests* instead of limits? How does CPU throttling interact with the scheduler's 10 ms preemption timeslice?
