# A project of your own

You choose a system, design it, build it, and show that it works. There is no reference solution and no hidden test. What replaces them is the process: somebody reviews your design *before* you write code, and you judge the result with a rubric that asks for evidence.

## Choose

Something that has to be right while other things go wrong, and that you can finish in two to four weeks of evenings. These are suggestions:

| Project | What makes it hard |
|---|---|
| A load balancer for TCP or HTTP, with health checks and draining | A backend dies in the middle of a request. Which requests may be repeated? |
| A job scheduler that survives a restart, with leases, retries and a dead-letter queue | A worker is slow, not dead, and its lease has run out. Now two have the job. |
| A log shipper for destinations that are slow or fail | The disk buffer is full. Whom do you disappoint? |
| A query engine over compressed column files | Memory has a limit, and the result of a join does not know that |
| A static analyser that finds one real kind of bug in Go programs, with `go/analysis` | False alarms. After ten of them, nobody reads the eleventh |

It is too small if you can hold all of its failures in your head. It is too large if the design document has a section "later".

**Rules:** the standard library, plus at most one dependency that the project cannot do without (such as `golang.org/x/tools` for the analyser). A program that somebody else can start. A repository of its own, or a directory here.

## The way

1. **Design.** Fill in [`DESIGN-TEMPLATE.md`](DESIGN-TEMPLATE.md). Two to four pages. If you cannot name the invariants, you do not know yet what you are building.
2. **Review of the design,** before any code. Give it to a person, or to an assistant with the [review checklist](REVIEW-CHECKLIST.md). Every finding gets an answer: changed, or not changed because. [`example/`](example/DESIGN.md) shows a design with its [review](example/REVIEW.md).
3. **Build,** failures first. Write the thing that lets the environment fail (the fake disk, the slow backend) before the feature that has to survive it.
4. **Mutants.** Break your own code in at least 8 ways that a tired colleague could, and see your tests fail. Keep them as patches or as specs for `tools/grade`.
5. **Failure tests** for every row in the table of failures in your design.
6. **Performance,** with the method from [M5 of the store](../store/m5-performance/README.md): baseline, hypothesis, change, `benchstat`, and one attempt that did not work.
7. **Look back.** One page: what did the design get wrong, when did you notice, and what would have shown it earlier?

## What you hand in

- [ ] The design, with the review and your answers
- [ ] The program, with tests, and a README with which a stranger gets it to run in five minutes
- [ ] At least 8 mutants, all killed, with the test that kills each one
- [ ] A test for every failure mode in the design
- [ ] The performance report
- [ ] The page that looks back

Then judge it with the [rubric](RUBRIC.md), or better, let somebody else do that.
