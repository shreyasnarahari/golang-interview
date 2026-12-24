# Explain: observability

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. Requests take 400 ms, the CPU is at 5%, and the CPU profile shows nothing but `net/http`. Which tool comes next, and why not another CPU profile?
2. The memory of a service grows. The `goroutineleak` profile is empty. Does that rule out a goroutine leak?
3. The mutex profile is empty, and a colleague concludes that there is no contention. What do you ask first?
4. Your flight recorder saves a trace for each request over one second. What happens during an outage of the database?
5. Why must `/debug/pprof/` not be on the public port? Name two different kinds of damage.
