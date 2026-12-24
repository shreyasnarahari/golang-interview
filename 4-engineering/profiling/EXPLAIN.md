# Explain: profiling

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. A pull request says: "Benchmark improved from 512 to 498 ns/op." What do you ask for, and why?
2. A function takes 8% of the CPU time. A colleague has a version that is four times as fast. What is the largest gain for the program, and how do you decide whether it is worth it?
3. The profile shows `runtime.mallocgc` at the top with 25%. Whose fault is that? Which command do you run next?
4. `benchstat` prints `~ (p=0.4 n=10)`. A reviewer reads "no performance impact". What is wrong with this sentence?
5. Eight goroutines each count their own work in `counts[i]++`. Using eight CPUs makes the program slower than one. Explain, and name two repairs.
