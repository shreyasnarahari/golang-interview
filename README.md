# Go interview prep

Exercises, notes and labs for learning Go, from the basics to the runtime.

> **This repository is being rebuilt.** It began as interview flashcards, and is becoming a path to working Go skill. [`plan/`](plan/) has the three stages. Stage 1 made the tests, the reference solutions and the technical statements trustworthy. Stages 2 and 3 will replace most of the exercises and all four capstones, so expect directories to move.

You need **Go 1.27.5** or newer, which `go.mod` requires. The exercises use only the standard library.

## Practise

Each module and capstone has a stub to fill in and one test suite. Edit the stub, then grade it:

```bash
make try U=06             # core-topics/06-*
make try U=rate-limiter   # capstones/rate-limiter
```

Every test is listed as `PASS`, `FAIL` with the reason, or `TODO` with the function that is still missing. The race detector is always on.

A pass is meant to say something. Each suite is itself tested against *mutants*, which are known-wrong versions of the solution, such as a counter without a lock. They are in [`grading/`](grading/), together with everything else that gives away answers, so stay out of there while you practise. The reference solutions are in `solutions/` or `solution/`. Read them after your own version passes.

## What is here

| Directory | Content |
|---|---|
| [`core-topics/`](core-topics/) | 15 modules, from data types to the scheduler. Each has notes (`README.md`), `exercises/`, `solutions/` and links (`resources.md`). |
| `core-topics/{05,11,12,14}-*/lab/` | Experiments with escape analysis, the scheduler, garbage collection and profiling. Predict the result first. The answers are hidden. |
| [`capstones/`](capstones/) | Four larger exercises: a rate limiter, a key-value store, a job queue and a small Redis-like server. Each README has the specification and the known limits of the reference. |
| [`real-interview-q/`](real-interview-q/) | Example interview questions by company, and three system-design walkthroughs. Some solutions are marked as defective on purpose. |
| [`tools/`](tools/) | `grade` runs and checks the suites, `mdcheck` runs the programs in the Markdown files, `ankiexport` turns the question banks into an Anki deck (`make anki`). |
| [`grading/`](grading/) | How each directory is graded: mutants, hidden checks and answer keys. **Spoilers.** |
| [`internal/claims/`](internal/claims/) | Tests for technical statements in the notes. |
| [`plan/`](plan/) | The rebuild plan. |

A sensible order is modules 01 to 10, then the capstones, then 11 to 15 with their labs. Take `rate-limiter` or `job-queue` first.

## How far to trust the notes

Statements about how Go behaves have different strengths, and the corrected ones say which they are:

- **[spec]** is guaranteed by the language specification or the memory model.
- **[documented]** is promised in the documentation or the release notes.
- **[implementation, Go 1.27]** is what this version does. It may change without notice.

Statements with a test in `internal/claims/` are checked on every CI run. Those without a label have not been reviewed in the same way.

## Check the repository

```bash
make tools   # once: installs the pinned linter and vulnerability checker in .bin/
make ci      # everything that CI runs on a pull request
```

`make ci` takes a few minutes. It checks formatting, lint, the tools, every solution and mutant, the claims, the programs in the Markdown files, and the labs. The [Makefile](Makefile) lists the individual targets.
