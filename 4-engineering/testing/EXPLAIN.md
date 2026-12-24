# Explain: testing

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. A package has 100% coverage and no failing test. Name two kinds of bug that can still be in it, and say why coverage cannot show them.
2. Your suite passes with `-race -count=100`. What have you learned about data races, and what have you not?
3. In a `synctest` bubble, a goroutine waits for a mutex that another goroutine holds while it sleeps for an hour. What happens to the test, and why?
4. When does `defer` in a test do the wrong thing where `t.Cleanup` does the right one?
5. A colleague makes a flaky test reliable by raising a sleep from 10 ms to 200 ms. What do you say in the review?
