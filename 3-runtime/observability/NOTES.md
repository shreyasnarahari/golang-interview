# Observability: asking a running program

You cannot attach a debugger to a service that is slow for one request in a thousand. You can ask the runtime. Four kinds of tools answer four kinds of questions, and most of the wasted time comes from asking the wrong one.

| Tool | Answers | Cost |
|---|---|---|
| **Metrics** | *How much, how often, since when?* Is there a problem? | nearly nothing, always on |
| **Profiles** | *Where?* Which lines use the CPU, the memory, the locks? | low, for some seconds |
| **Traces** | *What happened, in which order, and why did it wait?* | higher, for moments |
| **Logs** | *What was special about this request?* | depends on you |

Go from top to bottom. A metric says that something is wrong and when it began. A profile names the place. If the profile is empty although requests are slow, the time is spent *waiting*, and you need a trace.

## The profiles

| Profile | Counts | Good for |
|---|---|---|
| `cpu` | 100 samples per second for each running thread | busy programs |
| `heap` | sampled allocations: `inuse_space` is what is alive now, `alloc_space` everything since the start | memory that grows; garbage |
| `goroutine` | every goroutine with its stack | leaks, deadlocks, "where is everybody?" |
| `goroutineleak` | goroutines that can never wake up (Go 1.27) | leaks, without false alarms |
| `mutex` | time that others had to wait, charged to the one who *held* the lock | contention |
| `block` | time spent blocked on channels, locks, `select`, charged to the one who waited | slow hand-overs |

Mutex and block profiles are **off** by default. `runtime.SetMutexProfileFraction` and `SetBlockProfileRate` turn them on. **[documented]** An empty profile often means that nobody did.

Three traps:

- **A CPU profile does not show waiting.** A service that waits for a lock looks idle.
- **The heap profile shows who allocated, and not who holds on.** And `inuse_space` hides garbage, which is what makes the collector work.
- **`goroutineleak` finds only what is unreachable.** Goroutines waiting on a channel that is still in some global list do not count.

## Serving them

`import _ "net/http/pprof"` registers handlers on `http.DefaultServeMux`. If your public server uses that mux, the whole world can read your stacks and start profiles. Use a mux of your own for the public port, and a second listener for the profiles, on an internal address.

`pprof.Do(ctx, pprof.Labels("endpoint", "/search"), f)` attaches labels to the samples of `f` and of the goroutines that it starts. Then `go tool pprof -tagfocus` answers "what does *this* endpoint cost?"

## Metrics worth an alarm

`runtime/metrics` has about a hundred. These few find most problems:

- `/sched/goroutines:goroutines`: a line that only rises is a leak.
- `/sched/latencies:seconds`: how long runnable goroutines wait for a CPU. High means overload.
- `/gc/heap/live:bytes` and `/cpu/classes/gc/total:cpu-seconds`: memory and what it costs.
- `/sync/mutex/wait/total:seconds`: its rate is the number of goroutines that are waiting for locks on average.

In addition, for each service: the rate, the errors, the duration (as a distribution, not as an average) and how many requests are in progress.

## Execution traces

A trace records each start, stop and block of every goroutine, with a time and a reason. **[documented]** Since Go 1.21 the overhead is about 1 to 2% for many programs. It answers what no profile can: why did *this* request take 300 ms, when it used the CPU for 2 ms?

`go tool trace` has a timeline by processor. Look for gaps, for a goroutine that is runnable for a long time, and for rows of "MARK ASSIST". `trace.WithRegion` and `trace.Log` add your own names to it.

## The flight recorder

The interesting moment is over when you notice it. `trace.FlightRecorder` (since Go 1.25) keeps the last few seconds in memory, and writes them out when you say so. **[documented]** So a service can record itself all the time, and save a trace when something was slow: *after* the fact, with everything that led to it.

Two things to get right:

- **Save rarely.** In an outage, every request is slow. A recorder that saves each time makes the outage worse. Limit it to one per interval, and make the check and the decision one step.
- **Do not delay the request.** Take the snapshot at once and store it in the background.

There can be only one active flight recorder in a process. **[documented]**

## What you may rely on

**Guaranteed:**

- The names and the meaning of the profiles, and that sampling is an estimate. Two profiles of the same program differ a little.
- `metrics.All` lists what this version supports. Names can be added and removed.

**True today, but not promised:**

- The names of runtime functions in a profile, such as `gcAssistAlloc`.
- The overhead of each tool.

## Read next

- [Diagnostics](https://go.dev/doc/diagnostics): the overview from the Go team
- [`runtime/metrics`](https://pkg.go.dev/runtime/metrics) and [`net/http/pprof`](https://pkg.go.dev/net/http/pprof)
- [Flight Recorder in Go 1.25](https://go.dev/blog/flight-recorder)
