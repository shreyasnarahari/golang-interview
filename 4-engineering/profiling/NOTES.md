# Profiling: claims that survive a review

"I made it faster" is a claim about the world. It needs a number from before, a number from after, the spread of both, and a way for somebody else to repeat it. This unit is about the method. What the profiles contain is in [`observability`](../../3-runtime/observability/NOTES.md).

## The loop

1. **Say what has to become better, and by how much.** "The 99th percentile of `/search` below 50 ms." Without a goal, you never finish.
2. **Measure the present state**, and keep the result in a file.
3. **Write down a guess.** You will be wrong about half of the time, and you learn that only if you have written it down.
4. **Look at the profile**, and compare it with your guess.
5. **Change one thing.**
6. **Measure again, and compare with statistics.** No clear difference? Take the change back. Code that is more complicated without being faster is a loss.
7. Repeat, until the goal is reached. Then stop.

## Benchmarks that lie

- **Nobody uses the result.** The compiler removes work that has no effect. Any result below one nanosecond is suspicious.
- **The setup is included.** With the old `b.N` loop, call `b.ResetTimer()` after it.
- **The input changes.** The first iteration sorts, the others get sorted data. The first one fills the cache.
- **The input is not like the real one.** Ten elements fit into the first-level cache. Ten million do not.
- **The input is constant**, and the branch predictor learns it by heart.

`for b.Loop() { … }` (since Go 1.24) solves the first two: the loop alone is measured, and results and arguments of the calls in it are kept alive. **[documented]** The others are your job.

A micro-benchmark answers a question about a function. It does not tell you whether the function matters. Ask the profile of the whole program first.

## Noise

Two runs of the same binary differ: other processes, the clock rate, the temperature, where the memory happens to be. Differences of 5% are common on a laptop.

- Take 10 samples or more, with `-count 10`.
- Compare with [`benchstat`](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat). It shows the median, the spread, and `p`: the probability of seeing such a difference if there were none. `~` means "no difference shown". It does not mean "equal".
- Do not repeat a measurement until you like it. With enough attempts, `p` drops below 0.05 by chance.
- Measure old and new on the same machine at the same time, and the two in turns if you can.
- Allocations per operation have hardly any noise. If the goal allows it, use them.

A result can be significant and irrelevant. Two percent of a function that takes 1% of the time are nothing.

## Reading a profile

- **flat** is the time in the function itself, and **cum** includes everything that it calls. Start with `-top -cum` and go down until flat becomes large.
- `-list 'regexp'` shows the source with the cost of each line.
- Functions of the runtime are a symptom of something above them. For `mallocgc`, ask who allocates. For `memmove`, ask who copies.
- **`-diff_base old.pprof new.pprof`** shows only what has changed. A regression of 5% is invisible in a single profile and at the top of the difference. Both must come from the same amount of work, or be scaled with `-normalize`.

## Amdahl's law

If a part takes the share *p* of the time and becomes *s* times as fast, the whole takes 1 − p + p/s. A part with 20% that becomes infinitely fast saves 20%. So the largest block comes first, and after each step, the order is a different one.

## The hardware

The processor does not read bytes but **cache lines** of 64 bytes. **[implementation, amd64 and most arm64]** Two consequences:

- Going through a slice in order is many times faster than following pointers through the memory, with the same number of steps.
- Two cores that write to the same line slow each other down, also if they use different variables (**false sharing**). It shows as atomics or locks that are inexplicably expensive. Give each core a line of its own: a gap of 64 bytes, or a local variable that is added to the total at the end.

## Profile-guided optimisation

If the main package has a file `default.pgo`, `go build` uses this CPU profile. **[documented, since Go 1.21]** Hot functions are inlined more generously, and hot calls through interfaces get a direct path for the most frequent type. It costs you a longer build and a file that needs an update now and then. An old profile does no harm to correctness. **[documented]** The gain depends on the program. Measure it.

## What you may rely on

**Guaranteed:**

- A profile is a sample. Small differences between two of them mean nothing.
- `b.Loop` runs its setup once and keeps the calls in its body.

**True today, but not promised:**

- What gets inlined, and every number in nanoseconds.

## Read next

- [Profiling Go Programs](https://go.dev/blog/pprof), and [Profile-guided optimization](https://go.dev/doc/pgo)
- [More predictable benchmarking with testing.B.Loop](https://go.dev/blog/testing-b-loop)
