# Answers: what waits, and who runs next?

| Question | Answer | Why |
|---|---|---|
| network | about 2 | A goroutine that waits for the network does not occupy a thread. The runtime sets the socket to non-blocking, parks the goroutine, and asks the operating system (`epoll`, `kqueue`) which sockets are ready. One question covers all of them. |
| mutex | a few | The same: the goroutine is parked in a queue inside of the runtime. The operating system does not know about it. The few new threads come from waking up and starting 1,000 goroutines. |
| system call | about 1,000 | A thread that is inside of the kernel is lost for Go until it returns. The runtime takes its P away and gives it to another thread, and starts one if there is none. |
| who runs first | 4 | Each `go` puts the new goroutine into the slot `runnext` of the P and moves the previous one to the queue. When the starter waits, `runnext` comes first, and then 0, 1, 2 and 3 from the queue. |
| endless loop | about 10 ms | After 10 ms, the monitor thread asks for a preemption by signal. Before Go 1.14, the answer was "never". |
| limit of 2.5 | 3 | Since Go 1.25, the default follows the CPU limit of the cgroup, rounded up. **[documented]** Before that, it was 8: too many threads for the quota, and the kernel stops the process for the rest of each period. |
| limit of 0.5 | 2 | It never goes below 2, unless the machine has only one CPU. With one P, the garbage collector and the program could not run at the same time. |

The answers about threads, `runnext` and 10 ms are **implementation, Go 1.27**.

## The fix

With 40 renderings on 4 Ps, there are 10 runnable goroutines for each P. Each may run for up to 10 ms before it is preempted. A goroutine for a cheap request, or the one that accepts it, joins such a queue. So it waits for a good part of 100 ms, for work that takes a microsecond. No lock is involved, and the block profile is empty. The wait is visible in `/sched/latencies:seconds` and in a trace, as time between *runnable* and *running*.

The solution limits the renderings to one fewer than there are Ps. The same work is done, in the same time minus a quarter of the capacity. Those that wait stand in the queue of a channel and not in the run queues. One P is always nearly free, and whatever arrives runs at once.

Not a solution:

- **More Ps than CPUs.** Then the kernel divides the time, with the same effect and less control.
- **`runtime.Gosched()` in the loop.** It puts the goroutine at the end of the global queue. This shortens the wait and does not remove it, and it has to be in all of the code that computes, libraries included.
- **`runtime.LockOSThread` for the cheap ones.** It binds a goroutine to a thread, but the thread still needs a P.

Here, 60% of the throughput was allowed as the price. If that is too much, move the heavy work into another process, with a lower priority.
