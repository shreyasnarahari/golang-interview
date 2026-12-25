# Go, from the language to a system that keeps its promises

Units for learning to write, debug, measure and explain Go. In each one you build something, repair something, and answer questions about it. A grader runs your work against tests that are known to reject wrong solutions. At the end you build a key-value store that must not lose data, prove that it does not, make it fast, and defend the design.

**For whom:** you can program, and you have written some Go: the [Tour](https://go.dev/tour/) and a small program or two. You want to know *why*, and you have some months of evenings.

You need **Go 1.27.5** or newer, which `go.mod` requires, on Linux or macOS. Windows works with WSL. Everything uses only the standard library. One unit needs a C compiler.

## How a unit works

| Part | What you do | Command |
|---|---|---|
| `NOTES.md` | read, 10 minutes | |
| `drill/` | write short functions, each about one trap | `make try U=lifetimes/drill` |
| `build/` | write one component. Its promises are numbered, and each has tests | `make try U=lifetimes/build` |
| `debug/`, `fix/` | repair a broken or slow program, given only the symptom | `make debug U=lifetimes/debug` |
| `lab/`, `quiz/` | write down what you expect, then measure | `make predict L=allocation`, `make measure L=allocation`, `make check L=allocation` |
| `EXPLAIN.md` | answer in writing, and score yourself with the answers in `solution/` | |

Run `make tools` once, for the linter and `benchstat`. The other parts need nothing but Go.

**Two directories to stay out of** while you practise: `solution/` in each unit has the reference and the reasons, and [`grading/`](grading/) has the hidden checks, the broken variants and the answer keys.

The grader prints `PASS`, `FAIL` with the reason, or `TODO` with the function that is still missing. The race detector is on, except where speed is measured.

## The path

Do the levels in this order, with one exception: [`4-engineering/testing`](4-engineering/testing/) comes before level 2, because the later units ask you to write tests that catch bugs.

### Level 1: the language

- [ ] [`values-memory`](1-language/values-memory/NOTES.md): who shares what? Slices, strings, maps, `unique`
- [ ] [`methods-interfaces`](1-language/methods-interfaces/NOTES.md): method sets, a wrong nil, embedding, struct tags
- [ ] [`failure`](1-language/failure/NOTES.md): errors at a border, cleaning up, panics, taking things back
- [ ] [`generics-iterators`](1-language/generics-iterators/NOTES.md): constraints, `range` over functions, `iter.Pull`
- [ ] [`testing`](4-engineering/testing/NOTES.md): tests that can say no, virtual time, fuzzing, flaky suites

**Gate:** all drills and builds pass. Your tests reject at least 8 of the 10 broken caches.

### Level 2: concurrency

- [ ] [`lifetimes`](2-concurrency/lifetimes/NOTES.md): every goroutine has an owner. Build a group.
- [ ] [`channels-select`](2-concurrency/channels-select/NOTES.md): hand over, do not share. Build a batcher.
- [ ] [`sync-atomics`](2-concurrency/sync-atomics/NOTES.md): protect the invariant. Build a cache that loads once.
- [ ] [`context`](2-concurrency/context/NOTES.md): who gave up? Build a fetcher with retries.
- [ ] [`memory-model`](2-concurrency/memory-model/NOTES.md): prove that code is safe. 14 litmus programs, and a ring without locks.
- [ ] [`debug/`](debug/), programs 01 to 05 and 10

**Gate:** all builds pass 20 times in a row (`go run ./tools/grade -mine 2-concurrency -count 20`). At least 13 of 14 litmus programs, with the right rule.

### Level 3: the runtime

- [ ] [`allocation`](3-runtime/allocation/NOTES.md): stack or heap, and who decides? Build an encoder without allocations.
- [ ] [`scheduler-netpoller`](3-runtime/scheduler-netpoller/NOTES.md): what waits, and who runs next?
- [ ] [`gc`](3-runtime/gc/NOTES.md): when does it run, and what does it cost?
- [ ] [`observability`](3-runtime/observability/NOTES.md): three sick services, and a recorder for slow requests
- [ ] [`profiling`](4-engineering/profiling/NOTES.md): claims about speed that survive a review
- [ ] [`debug/`](debug/), programs 06 to 09, 11 and 12

**Gate:** `make check` passes for each lab, and you can explain every surprise from `make measure`.

### Level 4: engineering

- [ ] [`http-service`](4-engineering/http-service/NOTES.md): a service that behaves when its clients and its upstream do not. It uses your group and your cache.
- [ ] [`api-design`](4-engineering/api-design/NOTES.md): change a published package without breaking its users
- [ ] [`modules`](4-engineering/modules/NOTES.md): which version, and why? Build a module proxy, and release with it
- [ ] [`unsafe-cgo`](4-engineering/unsafe-cgo/NOTES.md): memory without guard rails, and when it is worth it. Needs a C compiler

**Gate:** the tests of `http-service` pass 20 times in a row, among them a real `SIGTERM` under load. All old clients of `api-design` still work.

### Level 5: systems

- [ ] [`store`](5-systems/store/README.md): one system in five milestones, each on your own code from the one before: a map with snapshots, a server that `redis-cli` can use, a log that survives a power loss, the tests that prove it, and a measured improvement
- [ ] The [defence](5-systems/store/DEFENCE.md) of its design: 20 questions, 45 of 60 points
- [ ] [`independent`](5-systems/independent/README.md): a project of your own. A design that is reviewed before you write code, and a rubric in place of a solution

**Gate:** `make store-crash MINE=1` loses no acknowledged write in 1,000 simulated power losses and 200 kills of the real process. Your tests reject all six broken versions of the log. The project gets 18 of 24 points, with nothing at 0.

## What it proves, and what it does not

| If you have finished | You can | The evidence |
|---|---|---|
| levels 1 and 2 | write concurrent code that is right, and find what is wrong in somebody else's | tests that run under the race detector, 20 times, and that are known to reject typical mistakes |
| level 3 | say why a program is slow or large, and show it | predictions that you wrote down before measuring, and repairs with a limit |
| level 4 | build a service, an API and a release that others can rely on | hostile clients, old clients, a clean machine |
| level 5 | design something that has to be right while other things fail | a harness of your own that catches planted bugs, and a defence |

**It does not prove** that you can work in a team, read a large foreign code base, or operate something for years. Nothing here is distributed: there is no consensus, no cloud and no Kubernetes. And a passed test is only as good as the test. The graders reject more than 400 broken variants, and all of those were written by the same authors as the tests.

## What else is here

| Directory | Content |
|---|---|
| [`debug/`](debug/) | Twelve broken programs. Eight of them were once thought to be correct solutions. |
| [`interview/`](interview/README.md) | Optional, for the time before an interview: 18 patterns, ten code reviews, three system designs, and 130 recall questions for Anki. The path does not need it. |
| [`tools/`](tools/) | `grade`, `lab`, `mdcheck`, `ankiexport`, and `newunit`, which creates a unit from a template. |
| [`internal/claims/`](internal/claims/) | Tests for technical statements in the notes. |

## How far to trust the notes

Statements about how Go behaves have different strengths, and the notes say which:

- **[spec]** is guaranteed by the language specification or the memory model.
- **[documented]** is promised in the documentation or the release notes.
- **[implementation, Go 1.27]** is what this version does. It may change without notice.

Each `NOTES.md` ends with "What you may rely on", which separates promises from habits. Many statements have a test in `internal/claims/`, and every lab compares its answer key with a new measurement in each CI run. Once a week, everything runs against the next version of Go, so that statements which are about to become false show up early. Numbers in nanoseconds are from one laptop and are there for their proportions.

## Check the repository

```bash
make tools   # once
make ci      # everything that CI runs on a pull request
```

That is formatting, lint, the tools, all solutions and more than 400 broken variants, the claims, the programs and links in the Markdown files, and the labs. The [Makefile](Makefile) lists the single targets.
