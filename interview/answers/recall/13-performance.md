# Profiles and benchmarks: answers

### 13.01

Use `for b.Loop()` (Go 1.24). **[documented]** It measures only the loop, so setup before it (reading fixtures, building mock datasets) does not count, and it keeps the arguments and results of calls in the loop body alive, so the compiler cannot remove the work:
```go
func BenchmarkWork(b *testing.B) {
	data := loadFixture()
	for b.Loop() {
		Work(data)
	}
}
```
Older benchmarks loop with `for i := 0; i < b.N; i++`. They need `b.ResetTimer()` after the setup, and must store the result in a package-level variable to defeat dead-code elimination. Related: `b.StopTimer()`/`b.StartTimer()` to exclude work inside the loop, and `b.ReportAllocs()` (or `-benchmem`) to include B/op and allocs/op.

**Then ask:** What happens in a `b.N` benchmark if you forget `ResetTimer` after expensive setup? How can the compiler invalidate a microbenchmark?

### 13.02

Run multiple iterations with `-count` and compare distributions with `benchstat` (`golang.org/x/perf`):
```text
go test -bench=. -benchmem -count=10 > old.txt
# make the change
go test -bench=. -benchmem -count=10 > new.txt
benchstat old.txt new.txt
```
`benchstat` reports the delta with a confidence interval and flags statistically insignificant results ("~ no change"). Also pin the environment: same machine, disable turbo/CPU scaling if possible, avoid background load, and check both ns/op and allocs/op.

**Then ask:** Why is `-count=1` insufficient? What can make benchmark results differ between your laptop and CI?

### 13.03

They are off by default and must be enabled:
```go
runtime.SetMutexProfileFraction(rate) // rate>0: ~1/rate of contention events sampled
runtime.SetBlockProfileRate(rate)     // rate in ns: blocking events longer than rate sampled (1 = all)
```
Then fetch `/debug/pprof/mutex` and `/debug/pprof/block`. The **mutex profile** shows where goroutines contend on locks (`sync.Mutex.Unlock` stacks with accumulated delay); the **block profile** shows time spent blocked on channel operations, `select`, mutexes and `WaitGroup`. Time in `time.Sleep` is not in it. **[implementation, Go 1.27]** Typical use: high tail latency with low CPU utilization → check goroutine dump, then mutex/block profiles for the contended lock.

**Then ask:** Why are these sampled rather than recorded unconditionally? How do you distinguish lock contention from channel blocking in the profiles?

### 13.04

Cores cache memory in cache lines — 64 bytes on amd64, 128 on arm64 (see `internal/cpu.CacheLinePadSize` in the runtime). If two goroutines on different cores write to *different* fields that share one line, every write invalidates the other core's copy, causing coherence traffic ("cache-line ping-pong") that can make scaling negative. Prevention: pad hot, independently-written fields to separate lines, or shard counters:
```go
type paddedCounter struct {
	v atomic.Int64
	_ [56]byte // pad so each counter owns a full 64-byte line (128 on arm64)
}
```
The Go runtime itself uses `cpu.CacheLinePad` in per-P structures. Cheaper structural fixes: per-P sharding (like `sync.Pool` and the runtime's own stat counters) or `atomic.Int64` already helps correctness but not false sharing.

**Then ask:** How would you detect false sharing in practice (CPU profile hints, `perf c2c`)? Why does increasing GOMAXPROCS sometimes make throughput worse?

### 13.05

A CPU profile is a statistical aggregate of on-CPU samples; an execution trace is a timestamped event log over a window: goroutine create/start/stop/block/unblock, which P and M each goroutine ran on, network/syscall blocking, channel and lock waits, GC phases including STW pauses, and user-defined regions/tasks (`runtime/trace`). This answers questions CPU profiles cannot: why a goroutine waited 5 ms before running, scheduler latency under high GOMAXPROCS, GC assist and STW stalls. Collect via `curl 'localhost:6060/debug/pprof/trace?seconds=5' > trace.out`, `go test -trace=trace.out`, or the `runtime/trace` API, then view with `go tool trace trace.out`. Go 1.21 cut the overhead of tracing by up to 10 times, and Go 1.22 overhauled the tracer so that a trace can be read in parts. **[documented]** Tracing in production is realistic, and since Go 1.25 `runtime/trace.FlightRecorder` can keep just the last few seconds.

**Then ask:** When would you choose a trace over the block profile? What trace view would you open first for a p99 latency spike?

### 13.06

The runtime has a timer deliver `SIGPROF` at 100 Hz of CPU time. On Linux each thread has a timer of its own (`timer_create`, since Go 1.18), and the process-wide `setitimer(ITIMER_PROF)` only covers threads that Go did not create; other Unix systems use `setitimer` alone. **[implementation, Go 1.27]** When it fires, the signal handler asynchronously records the interrupted goroutine's stack into a lock-free profile buffer. Because sampling only fires on threads executing Go code, the profile measures **on-CPU** time only. Blind spots: goroutines blocked on I/O, locks, or channels are invisible (use goroutine/block/mutex profiles or a trace); the signal-based mechanism can skew against short syscall-heavy functions; and flat-time aggregation hides latency distribution. Overhead is low (a few percent), which is why continuous production profiling (e.g. via `/debug/pprof/profile` scrapers) is standard practice.

**Then ask:** A service uses 15% CPU but has terrible p99 — why is the CPU profile unhelpful here, and what do you grab instead? Why is sampling preferred over instrumentation for CPU profiling?

### 13.07

Flat CPU + worse p99 means goroutines are **waiting**, not computing — a CPU profile will show nothing, so start with off-CPU evidence. Steps: (1) grab a **goroutine profile** (`/debug/pprof/goroutine?debug=1` or `debug=2` for full stacks) to see where goroutines pile up — look for thousands blocked on the same channel, lock, or DB call; (2) enable and fetch **mutex** (`runtime.SetMutexProfileFraction`) and **block** (`runtime.SetBlockProfileRate`) profiles to quantify contention introduced by the deploy; (3) capture a 5-second **execution trace** (`/debug/pprof/trace?seconds=5`) to inspect scheduler latency, GC STW events, and per-goroutine blocking timelines; (4) diff a **heap/allocs** profile against the pre-deploy baseline in case new allocations increased GC pressure; (5) correlate with deploy diff — typical culprits are a new mutex around a hot path, a shared resource with reduced concurrency (smaller connection pool), or an added synchronous downstream call. Fix, then verify with before/after benchmarks using `-count=10` + `benchstat`, and consider committing a refreshed `default.pgo` so PGO keeps matching production behavior.

**Then ask:** Why not start with the CPU profile here? How would you set up continuous profiling so next time you have pre-incident baselines automatically?
