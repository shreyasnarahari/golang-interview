# The scheduler and the network poller

Go runs many goroutines on few threads. Most of the time you need not think about it. You do when latency is high while the CPU is not full, when it is high *because* the CPU is full, or when a process has thousands of threads.

## Three letters

- **G** is a goroutine: a stack, and the place where it goes on.
- **M** is a thread of the operating system.
- **P** is the right to run Go code. There are `GOMAXPROCS` of them. An M needs a P to run Go code, and does not need one inside of a system call.

Everything in this section is **[implementation, Go 1.27]**. Each P has a queue for up to 256 runnable goroutines, and one slot, `runnext`, that comes before the queue. When a P has nothing to do, it looks into its own queue, the global one and the network poller, and then steals half of another P's queue. Every 61st time it looks at the global queue first, so that nobody starves there.

`runnext` is why a goroutine that you have just started, or woken up with a channel, tends to run next. This is good for pairs that talk to each other. It is a bad thing to rely on.

## Runnable is not running

A goroutine is in one of three states that matter:

- **running:** it has a P,
- **runnable:** it could go on, and waits for a P,
- **waiting:** for a channel, a lock, the network, a timer.

The time spent *runnable* is **scheduling latency**. No lock profile shows it, because nothing is locked. It shows in the metric `/sched/latencies:seconds`, and in an execution trace. If it is high, there is more work than CPU, at least for moments.

A goroutine may run for about 10 ms before the runtime preempts it. The monitor thread `sysmon` sends a signal, so even a loop without function calls is stopped (since Go 1.14). With 10 busy goroutines for each P, a newcomer can wait for ten such slices.

What helps is to **limit the work that uses the CPU** to a bit less than `GOMAXPROCS`. The rest waits for a semaphore, which costs nothing. More goroutines do not make a computation faster, only the queue longer.

## Waiting for the network costs no thread

The code looks blocking: `conn.Read(buf)`. Underneath, the socket is non-blocking. If there is no data, the goroutine is parked, and the runtime asks the kernel with `epoll`, `kqueue` or their equivalent which sockets are ready. **[implementation]** So 100,000 idle connections need 100,000 small stacks and a handful of threads. This is why Go does without callbacks and `async`.

The same is true for pipes and for timers. It is **not** true for:

- regular files: the kernel always reports them as ready, so a read from a slow disk blocks a thread,
- cgo calls,
- `net.LookupHost`, if the resolver of the C library is used,
- system calls that you make yourself.

## System calls cost a thread

An M in a system call is lost for as long as it takes. If it takes more than some 20 µs, `sysmon` takes the P away and gives it to another M, and starts a new one if none is idle. So 1,000 goroutines in blocking calls need 1,000 threads. The limit is 10,000. After that, the program crashes. **[documented]** (`debug.SetMaxThreads`) Threads are never given back. **[implementation, Go 1.27]** Limit the number of goroutines that do file I/O or cgo at the same time.

## GOMAXPROCS and containers

A CPU limit in a container is a quota: so many milliseconds of CPU time for each period of 100 ms. When it is used up, all threads of the process stop until the next period. Until Go 1.24, `GOMAXPROCS` was the number of CPUs of the *machine*. A process with a limit of 2 on a machine with 64 CPUs could use up its quota within 3 ms and then stand still for 97 ms, which shows as a high 99th percentile.

Since Go 1.25, the default takes the limit into account, rounded up, with a minimum of 2, and is updated when the limit changes. **[documented]** This needs `go 1.25` or later in `go.mod`. It looks at the *limit*, not at the *request*. A container without a limit still sees the whole machine.

## Measuring latency without lying

A load generator that sends the next request only when the last one has been answered measures too little. While the server hangs, it sends nothing, so the worst moment gives one bad number instead of a thousand. The same happens if you start the clock when the request is *sent* and the sender was late itself. This is called **coordinated omission**. Plan the times in advance, and measure from the planned time.

And look at percentiles. A page that needs 100 requests is as slow as the slowest of them, so its users see your 99th percentile more often than not.

## What you may rely on

**Guaranteed:**

- Every runnable goroutine runs at some point. The scheduler is preemptive.
- A blocked goroutine uses no CPU time.

**True today, but not promised:**

- Any order in which goroutines run. Code that needs an order has to create it.
- All numbers: 10 ms, 256, 61, 20 µs.

## Read next

- [Diagnostics](https://go.dev/doc/diagnostics#execution-tracer) and [More powerful Go execution traces](https://go.dev/blog/execution-traces-2024)
- [Container-aware GOMAXPROCS](https://go.dev/blog/container-aware-gomaxprocs)
- The comment at the start of [`runtime/proc.go`](https://go.dev/src/runtime/proc.go)
