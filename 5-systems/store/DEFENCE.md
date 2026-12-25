# The defence

Twenty questions about *your* store. Do this when M5 is finished, with somebody who asks back. Reading the questions alone and nodding does not count.

## Score

| Points | The answer is |
|---|---|
| 0 | wrong, or "I would have to look" |
| 1 | recalled: right, as it could be in a book |
| 2 | reasoned: it follows from the design, and you can say what would break otherwise |
| 3 | reasoned with evidence: a line of your code, a test that fails without it, or a number that you measured |

**Pass: 45 of 60, with no 0 on a question marked D (durability) or C (concurrency).**

A 3 needs evidence that the examiner has *seen*. "There is a test for that" is a 2 until the test is on the screen.

## Questions

**Durability**

1. **D** Show the exact line after which a write is safe. What if the machine dies one instruction earlier?
2. **D** A sync returns an error. What do you do with this write, the next one, and the store? Why not try again?
3. **D** The process is killed and started again, and it reads its log. Is what it has read on the disk?
4. **D** At which moment may an old log file be removed? Walk through a power loss just before and just after it.
5. **D** The last record in the log does not match its checksum. What happened? Can you be sure? What do you tell the operator?
6. **D** What does a client lose with `SyncEvery`? Does your answer change if the process is killed and the machine survives?

**Concurrency**

7. **C** Which operations hold which locks, and in what order? What would break if that order changed?
8. **C** Two clients swap the same key at the same time. Show why exactly one succeeds.
9. **C** Somebody loops over a million keys while others write. What does the loop see, who waits, and what does it cost?
10. **C** A key expires at the moment at which somebody overwrites it. Which orders are possible, and what does each one lead to?
11. **C** During a shutdown, a client has sent ten commands and seen three replies. What happened to the other seven?
12. **C** Name every goroutine in the process. Who ends it, and who waits for its end?

**Limits and failures**

13. What is the most memory that one client can make you use? Add it up.
14. The disk is full. What do clients see? What happens when there is space again?
15. The process has no file descriptors left. What do old and new clients notice?
16. What would you change for values of 10 MB? For ten million keys? For 90% writes?

**Evidence**

17. Which of your guarantees come from the Go specification, which from the documentation, and which from what the runtime does today?
18. How do you know that your crash tests can find a bug? Which bug can they *not* find?
19. What limited the throughput before M5, and what limits it now? How do you know?
20. What is the weakest part of this system, and how would you find out if it failed in production?

## As a mock review

With a person, give them this page. With Claude or another assistant, open it in the repository and use this prompt:

> You are the examiner in a design review of the key-value store in `5-systems/store`. The author is me. Read `SPEC.md`, my `DESIGN.md`, my code in `m1-core`, `m2-server` and `m3-durability`, and my `m5-performance/REPORT.md`. Do not read `solution/` or `grading/`.
>
> Ask me the questions in `DEFENCE.md` one at a time, in an order of your choice, and wait for my answer. After each answer, ask at least one follow-up that depends on what I said or on what my code does. If I claim something, ask for the line, the test or the measurement, and check it yourself: open the file, or run the test. If the evidence does not show what I claim, say so.
>
> Do not help me, do not suggest answers, and do not soften the score. After each question, write down the points from the table with one sentence of reason. At the end, give me the total, whether I passed, the three weakest answers, and for each of them what I should read or try.

Afterwards, write the score and the three weakest answers into your `DESIGN.md`. [`solution/DEFENCE.md`](solution/DEFENCE.md) has the answers for the reference, and the points that an examiner should insist on. Read it only after your own defence.
