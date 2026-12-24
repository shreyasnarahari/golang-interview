# Explain: the garbage collector

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. A service has a live heap of 2 GiB, allocates 500 MiB per second, and runs with `GOGC=100`. How often is there a collection? What changes with `GOGC=300`, and what does it cost?
2. The container has a limit of 4 GiB. Somebody sets `GOMEMLIMIT=4GiB` and `GOGC=off`. Name two things that can go wrong.
3. The stops are below 100 µs, and still the slowest requests are the ones during a collection. Explain.
4. A cache of 10 million entries has the type `map[string]*Entry`. Which three kinds of pointers does the collector follow for each entry? Which ones can go, and how?
5. Why can a tool that only collects a few megabytes spend 20% of its time in the collector?
