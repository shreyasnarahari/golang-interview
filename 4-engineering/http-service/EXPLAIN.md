# Explain: the HTTP service

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. Your handler has a limit of 5 seconds, and `WriteTimeout` is 5 seconds too. What do clients see when the upstream hangs?
2. Why does a service that lets excess requests wait give *worse* answers than one that refuses them?
3. In which order do you shut down, and which symptom does each wrong order have?
4. A handler calls another service. On a status of 500 it returns early, without touching the body. What happens under load?
5. `Above` returns 40 rows instead of 1,000, without an error. Name the line that is missing, and say how often you would notice.
