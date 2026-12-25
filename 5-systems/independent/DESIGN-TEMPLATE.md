# <Name>: design

Author, date, status (draft, in review, accepted). Two to four pages.

## What it is for

Three sentences. Who uses it, and what do they do without it?

## Requirements

What it has to do, with numbers: how many, how large, how fast, how long. Mark every number as measured, required or guessed.

**Not included:** what somebody could expect, and will not get.

## Invariants

Numbered statements that are true at every moment, whatever fails. Each one must be possible to test. "Reliable" is not an invariant. "A job that was accepted is executed at least once, or is in the dead-letter queue" is one.

1.
2.
3.

## Interface

What a user sees: commands, endpoints, types. With the errors, and what a caller should do about each.

## How it works

One drawing or one page. The parts, who owns which data, and which goroutines there are. For each goroutine: who starts it, and who waits for its end?

## What can fail

| What fails | How do we notice? | What happens then? | Which invariant is at risk? | Test |
|---|---|---|---|---|
| | | | | |

Include the slow cases. Something that is slow does more damage than something that is dead.

## Limits

For everything that somebody else controls (sizes, counts, durations): the limit, and what happens when it is reached.

## Alternatives

At least two for the most important decision, and why each lost. If you cannot say anything good about them, you have not looked.

## How will we know that it works?

What you will test, what you will measure, and what an operator can see while it runs.

## Open questions

What you do not know yet, and how you will find out.
