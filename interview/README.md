# The interview track

This is optional. Nothing on the [path](../README.md) needs it, and whoever has finished the path has learned more than an interview asks. What an interview adds is the format: a clock, somebody who watches, and questions that begin with "and what if". That can be practised, and this is for it.

**When:** after the path, some weeks before an interview. If you find in `patterns/` that you do not know *how* something works, go back to the unit. More patterns will not help.

| | What it is | Time |
|---|---|---|
| [`patterns/`](patterns/README.md) | 18 problems with tests that fail, and three questions each | 25 to 40 minutes each |
| [`code-review/`](code-review/README.md) | ten programs with defects, and a key that scores your list | 15 minutes each |
| [`system-design/`](system-design/README.md) | three walkthroughs of designs, to be told aloud | 45 minutes each |
| [`recall/`](recall/README.md) | 130 short questions, also for Anki (`make anki`) | 10 minutes a day |
| [`answers/`](answers/) | the solutions of all of them, kept apart | |

The problems are sorted by topic and not by company. Who asks what cannot be verified, and it changes. What is the same everywhere: rate limiters, caches, pools, queues, and the question of what happens when something fails.

## How to practise a pattern

1. Set the clock. Read the README and the contract, and say aloud what you would ask. The contract has the answers.
2. Say your plan in two minutes *before* you write: the data, who may touch it, how it ends.
3. Write. Talk while you do.
4. `make try U=patterns/NAME`. If something fails, find it as you would in front of somebody: say what you expect, then look.
5. Answer the three questions aloud, then read the [answers](answers/).

If the time is up, stop, and read. Do the same pattern again after a week. The second time should take half as long. If it does not, you have read the answer and not understood it.
