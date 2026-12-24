# Explain: context

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. A database call returns `context deadline exceeded`. Name three different limits that could be behind it. How does your code find out which one it was?
2. A handler starts `go audit(r.Context(), event)` and returns. What goes wrong? What do you write instead, and what is still missing then?
3. Why is `time.Sleep(backoff)` in a retry loop a bug, even though the program works?
4. `stop := context.AfterFunc(ctx, f)`. `stop()` returned false. What do you know about `f`, and what do you not know?
5. A service makes three attempts for each call. It is called by a gateway that makes three attempts, and this by a client that does the same. The service's database becomes slow. What happens, and what would you change?
