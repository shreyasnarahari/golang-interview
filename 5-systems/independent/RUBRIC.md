# Rubric

Eight areas, 0 to 3 points each. **Pass: 18 of 24, with nothing at 0.**

The judge has to *see* what the points are for. An intention, or "there is a test somewhere", is worth nothing.

| | 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| **Correct under concurrency** | the race detector or a repeated run fails | clean with `-race -count=20` | and every goroutine has an owner, every invariant about shared data has a test | and the tests find a planted race or lost update in each of the critical places |
| **Handling of failures** | a failure that is in the design loses data or hangs | failures are handled, some without a test | every row in the failure table has a test | and combinations are tested: a second failure while the first one is handled, and slow instead of dead |
| **Quality of the interface** | one cannot use it without reading the code | documented, with errors | hard to use in a wrong way, errors can be told apart, limits are documented | and somebody else has used it, and their problems are fixed or written down |
| **Strength of the tests** | no mutants, or some survive | 8 mutants killed | and each invariant has at least one | and somebody else has written 4 more, and at least 3 were killed at first |
| **Evidence for performance** | no numbers, or numbers without a baseline | baseline and result | with `benchstat`, 10 samples, and a hypothesis that was written before | and one attempt that did not work, and what limits it now |
| **Operation** | one cannot tell from outside whether it works | logs that help, an orderly end | metrics or status for each limit and each failure that needs a person | and a page for the person on call, tried out with a real failure |
| **Clarity of the design** | the document describes another system than the code | it fits | decisions with alternatives and costs | and somebody who has read only the document can predict what the system does in a case that it does not mention |
| **Honesty about limits** | claims without evidence | the limits are listed | with the conditions under which each promise ends | and the page that looks back names a mistake that nobody else had found |

## How to judge

1. Start the program with its README, as a stranger. Stop the time.
2. Choose two invariants, and try to break them for 20 minutes each. This decides about the first two rows more than any reading does.
3. Remove or change three lines that look important, and run the tests.
4. Read the design last, and look for sentences that you have just seen to be false.
5. Write one sentence of reason for every number.

If the result is 18 or more with a 0 somewhere, it has not passed. The 0 is what will wake you up at night.

## Tried once

To find out whether the rubric works, it was applied to the reference of the [store](../store/README.md), by its author, on 2026-12-25:

| Area | Points | Reason |
|---|---|---|
| Concurrency | 3 | lost updates, stale reads and a batch that sees the past are all planted and found |
| Failures | 3 | pairs of failures are tried systematically |
| Interface | 2 | errors and limits are documented; nobody else has used it |
| Tests | 2 | every invariant has mutants, but all of them are by the author |
| Performance | 3 | see the [report](../store/solution/m5-performance/REPORT.md) |
| Operation | 1 | logs and an orderly end; no metric shows that the store refuses writes |
| Design | 2 | decisions with costs; nobody has tried to predict anything from it |
| Honesty | 2 | limits with conditions; there is no page that looks back |

**18 of 24: just passed.** That fits. The two rows that need somebody else cannot reach 3 alone, and the weak operation is real. Before the trial, "Operation" had no row for 1 that an orderly end would satisfy, and "Concurrency" gave 3 points for a clean race detector, which any program without concurrency would have got.
