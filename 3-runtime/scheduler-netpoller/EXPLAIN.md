# Explain: the scheduler

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. A process has 3,000 threads. Its goroutines mostly wait. Name two likely reasons and one that you can rule out.
2. Requests are slow, the CPU is at 100%, and the block and mutex profiles are nearly empty. What are the goroutines waiting for? How do you prove it?
3. What does a CPU limit of 2 do to a program built with Go 1.24 on a machine with 32 CPUs? Describe what the latency graph looks like.
4. A program prints 4, 0, 1, 2, 3 on every run. A colleague wants to use this order. What do you say, and what does the runtime do to produce it?
5. Your load test reports a 99th percentile of 5 ms. Users complain about pauses of a second. How can the test miss them?
