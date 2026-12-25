# Go, from the language to the runtime

Units for learning to write, debug, measure and explain Go. In each one you build something, repair something, and answer questions about it. A grader runs your work against tests that are known to reject wrong solutions.

You need **Go 1.27.5** or newer, which `go.mod` requires. Everything uses only the standard library.

> The path is complete up to the point where Stage 3 of the [plan](plan/) begins: a growing project of your own, API design, modules, and `unsafe`. The four [capstones](capstones/) and the [interview material](real-interview-q/) are from an earlier version of this repository, and will change then.

## How a unit works

| Part | What you do | Command |
|---|---|---|
| `NOTES.md` | read, 10 minutes | |
| `drill/` | write short functions, each about one trap | `make try U=lifetimes/drill` |
| `build/` | write one component. Its promises are numbered, and each has tests | `make try U=lifetimes/build` |
| `debug/`, `fix/` | repair a broken or slow program, given only the symptom | `make debug U=lifetimes/debug` |
| `lab/` | write down what you expect, then measure | `make predict L=allocation`, `make measure L=allocation`, `make check L=allocation` |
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

## What else is here

| Directory | Content |
|---|---|
| [`debug/`](debug/) | Twelve broken programs. Eight of them were once thought to be correct solutions. |
| [`capstones/`](capstones/) | Four larger exercises from the old version, graded with `make try U=rate-limiter`. |
| [`real-interview-q/`](real-interview-q/) | Example interview questions by company, three system-design walkthroughs, and 224 [recall questions](real-interview-q/recall/) for Anki (`make anki`). Some solutions are marked as defective on purpose. |
| [`tools/`](tools/) | `grade`, `lab`, `mdcheck`, `ankiexport`, and `newunit`, which creates a unit from a template. |
| [`internal/claims/`](internal/claims/) | Tests for technical statements in the notes. |

## How far to trust the notes

Statements about how Go behaves have different strengths, and the notes say which:

- **[spec]** is guaranteed by the language specification or the memory model.
- **[documented]** is promised in the documentation or the release notes.
- **[implementation, Go 1.27]** is what this version does. It may change without notice.

Each `NOTES.md` ends with "What you may rely on", which separates promises from habits. Many statements have a test in `internal/claims/`, and every lab compares its answer key with a new measurement in each CI run. Numbers in nanoseconds are from one laptop and are there for their proportions.

## Check the repository

```bash
make tools   # once
make ci      # everything that CI runs on a pull request
```

It takes about six minutes: formatting, lint, the tools, all solutions and more than 280 broken variants, the claims, the programs and links in the Markdown files, and the labs. The [Makefile](Makefile) lists the single targets.
