# Twelve broken programs

Reading correct code teaches you what correct code looks like. It does not teach you what to do when a service stops at three in the morning. Each program here has a real mistake. Eight of them were reference solutions or example answers in earlier versions of this repository, and everybody thought that they were right.

| | Program | What people say about it |
|---|---|---|
| 01 | [The job queue that stops](01-job-queue-stops/) | "CI sometimes hangs for ten minutes." |
| 02 | [The double charge](02-double-charge/) | "A few customers a day pay twice." |
| 03 | [The breaker that opens for no reason](03-breaker-opens/) | "And it does not protect us when it should." |
| 04 | [The order that is not filled](04-order-not-filled/) | "I can see the offer on the screen." |
| 05 | [The scan that is out of order](05-scan-out-of-order/) | "The oldest data has disappeared." |
| 06 | [The limit that can be bypassed](06-limit-bypassed/) | "One client gets ten times its share." |
| 07 | [The memory that grows with one user](07-memory-grows/) | "We restart it every night." |
| 08 | [The reads that stall](08-reads-stall/) | "Once an hour, everything hangs." |
| 09 | [The client that needs all of the memory](09-one-client/) | "There were only ten connections." |
| 10 | [The workers that survive](10-workers-survive/) | "It does not shut down, or it panics." |
| 11 | [The output that is corrupted](11-corrupted-output/) | "It works in the test environment." |
| 12 | [The report that became slow](12-slow-after-refactor/) | "We only tidied up." |

Four units have a broken program of their own as well: [lifetimes](../2-concurrency/lifetimes/debug/), [channels-select](../2-concurrency/channels-select/debug/), [memory-model](../2-concurrency/memory-model/debug/) and [testing](../4-engineering/testing/debug/).

## How to work

1. **Read the symptom, not the code.** Run the command and see it with your own eyes. If you cannot reproduce a problem, you cannot know that you have solved it.
2. **Write down a guess, and what would disprove it.** Then look for exactly that. A change that "might help" is not an experiment.
3. **Let a tool point to the place.** The table below says which one answers which question.
4. **Explain everything you have seen.** If your theory explains why it fails and not why it usually works, you do not have it yet.
5. **Repair the cause, then look for its siblings.** The same mistake is often in the neighbouring function.
6. **Write the test that would have found it.** It has to fail on the original every time. A test that needs luck needs a better idea, such as a channel that holds the critical moment open.

| Question | Tool |
|---|---|
| Where is everybody waiting? | `SIGQUIT` (Ctrl+\\), or the `goroutine` profile |
| Who is blocked for ever? | the `goroutineleak` profile |
| Which two accesses conflict? | `go test -race` |
| What keeps the memory alive? | the heap profile, `-sample_index=inuse_space` |
| Who makes all the garbage? | the heap profile, `-sample_index=alloc_space` |
| Where does the CPU time go? | the CPU profile |
| Who waits for whom, and when? | an execution trace |

## Grading

```bash
make debug U=debug/01
```

The grader runs a hidden check on your version. Then it runs your `regression_test.go` twice: on your version, where it has to pass, and on the original, where it has to fail. Finally, it looks for a `DIAGNOSIS.md` with something under each heading. Only you can judge whether that text is right. Compare it with the one in the program's `solution/` directory, but not before you have written your own.
