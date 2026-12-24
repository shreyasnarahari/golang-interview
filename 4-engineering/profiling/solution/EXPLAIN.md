# Answers: profiling

1. At least 10 samples of both versions, compared with `benchstat`, and the machine and the Go version. Two single runs of the same code easily differ by 3%, so the numbers do not show anything. Also ask what the function contributes to the whole program.
2. 8% × (1 − 1/4) = 6% of the CPU time. If the function disappeared altogether, it would be 8%. Compare that with the price: is the new version longer, harder to understand, or harder to change? 6% of a thousand machines is sixty machines. 6% of a tool that runs once a day is nothing.
3. Not the runtime's. The allocator does what it is told. Look at who calls it: `go tool pprof -peek runtime.mallocgc`, or better a heap profile with `-sample_index=alloc_space` or `alloc_objects`. That shows the lines that allocate.
4. `~` says that these 10 samples do not show a difference. It may be there and be smaller than the noise. If the spread is ±10%, a slowdown of 5% stays invisible. "No impact measured, with a spread of ±x%" would be correct.
5. The elements of the slice are next to each other, eight of them on one cache line. Each increment needs the line exclusively, so it travels between the cores all the time. Repairs: count in a local variable and store it once at the end, or put a gap of 64 bytes between the counters. The first one is simpler and faster.
