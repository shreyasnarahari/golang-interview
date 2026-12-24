# Stage 2 (Next): build the skill path

- **Branch:** `stage-2-skill-path`
- **Depends on:** Stage 1 exit gate ([1-now.md](1-now.md))
- **Next stage:** [3-later.md](3-later.md)
- **Status:** done, on local `main`, not pushed. See "Handoff out" at the end.

This stage replaces short recall exercises with units where the learner writes, debugs, race-tests, profiles and explains real components. It is the largest stage. It is split into parts A–G, and each part can be its own session.

---

## Kickoff prompts

**First session**

> Read `plan/2-next.md` in full, then "Handoff out" in `plan/1-now.md`. Confirm the Stage 1 exit gate still passes before changing anything. Then carry out Part A and Part B of Stage 2 on a new branch `stage-2-skill-path`. Commit at each checkpoint. Do not push. Update the progress log at the bottom of the file when you stop.

**Every later session**

> Read `plan/2-next.md`, including its progress log. Continue Stage 2 on branch `stage-2-skill-path` with the next unfinished part. Do one part, run its check, commit, update the progress log, then stop and report.

---

## Handoff in

### What Stage 1 left you

- `tools/grade` runs each unit's suite against its solution and against known-wrong mutants, using `go test -overlay`. It finds units by `grade.json`.
- Go 1.27, `testing/synctest`, lint and CI all work.
- `internal/claims/` holds tests for technical statements.
- Units are still in `core-topics/NN-*/` and `capstones/`.

If "Handoff out" in Stage 1 is empty or its gate fails, stop and finish Stage 1.

### What the learner lacks today

- **No ramp.** Solutions for the 15 modules total under 300 lines. Capstones then ask for 170–280 lines of concurrent code each.
- **No debugging.** There is no broken program anywhere in the repo.
- **No memory model.** It gets three passing mentions, with no link to `go.dev/ref/mem`.
- **No production HTTP.** Server timeouts, `http.Client`, `httptest` and request size limits never appear.
- **Labs show the answers.** Nothing has to be predicted, fixed or measured.

### Decisions already made

1. Target layout is below. Units are organised by skill, not by interview topic.
2. A unit is finished only when `grade` passes with at least 4 mutants and a debug task.
3. Gates use counts, ratios and allocations, never raw nanoseconds, because machines differ.
4. Standard library only in learner code. `golang.org/x/perf/cmd/benchstat` is allowed as a tool.
5. Old notes are source material. Move only what is correct and needed, and rewrite the rest.
6. **Added since the review's roadmap:** the testing unit and the profiling unit are built here, because the concurrency units need the first and the runtime labs need the second.

### Out of scope

The evolving store/server, the independent project, the interview track, and the modules, API-design and `unsafe`/cgo units. Leave `capstones/` and `real-interview-q/` where they are.

### Traps

- `synctest` treats channel waits, `WaitGroup.Wait`, `Cond.Wait` and `time.Sleep` as durably blocked. Mutexes, network I/O and system calls are not, so use `net.Pipe` or real time for those.
- Goroutines started in a bubble must finish before the test function returns.
- The race detector only sees code that runs. A memory-model answer key must come from reasoning, with `-race` as supporting evidence.
- Do not reveal the design in stub comments. Stage 1 found a stub that told learners to write the bug.

---

## Target layout

```
1-language/
    values-memory/  methods-interfaces/  failure/  generics-iterators/
2-concurrency/
    lifetimes/  channels-select/  sync-atomics/  context/  memory-model/
3-runtime/
    allocation/  scheduler-netpoller/  gc/  observability/
4-engineering/
    testing/  profiling/  http-service/          (Stage 3 adds modules/, api-design/, unsafe-cgo/)
debug/
    01-…/ to 12-…/
capstones/  real-interview-q/                    (untouched until Stage 3)
tools/  internal/claims/
```

**Where the old modules go**

- 01, 02, 05 → `1-language/values-memory` and `3-runtime/allocation`
- 04 → `1-language/methods-interfaces`
- 03, 09 → `1-language/failure`
- 10 → `1-language/generics-iterators`
- 06, 07, 08 → `2-concurrency/*`
- 11, 12 → `3-runtime/scheduler-netpoller` and `3-runtime/gc`
- 14 → `4-engineering/profiling` and `3-runtime/observability`
- 15 → `4-engineering/testing`
- 13 stays in `core-topics/` for Stage 3
- Question banks move to `real-interview-q/recall/` unchanged

### Unit template

```
unit-name/
├── NOTES.md        # 800–1,500 words; each runtime statement labelled spec / documented / implementation (version)
├── drill/          # 2–4 short functions, each teaching one trap
├── build/          # one component, 80–200 lines, with written invariants
├── debug/          # one broken program, symptom only
├── EXPLAIN.md      # 4–6 questions with a scoring rubric, no answers inline
├── solution/       # build and drill solutions, debug write-up, explain answers
├── mutants/        # whole-file mutants, where old/new is not enough
└── grade.json
```

`NOTES.md` always ends with a section titled "What you may rely on", which lists guarantees and separates them from current behaviour.

### Unit checklist

- [ ] Invariants are written as numbered statements, and each has a test.
- [ ] `grade` passes: solution green, at least 4 mutants killed, `-count 20` clean.
- [ ] The original debug program fails its hidden check, and the solution's fix passes.
- [ ] The stub states the contract without describing the design.
- [ ] Every technical claim in `NOTES.md` is cited, or tested in `internal/claims/`.
- [ ] `EXPLAIN.md` answers are in `solution/`, not beside the questions.

---

## Part A. Structure and tools

1. Create the layout and move files with `git mv`. Update links, Makefile targets and `grade.json` paths. Commit the move separately from any edits.
2. Add `tools/newunit`, which creates a unit from the template.
3. Extend `tools/grade`:
   - `-tests <unit>`: the learner writes the tests. Run *their* test file against the solution, which must pass, and against hidden mutants. Report the kill score.
   - `-debug <name>`: run the hidden check, then require the learner's own regression test to fail on the original program and pass on their fix.
4. Add `tools/lab` for predict-measure-fix labs:
   - `lab predict <name>` writes `predictions.json` with the questions and empty answers.
   - `lab measure <name>` refuses to run while an answer is empty. Then it runs the lab's measurement, a Go program that prints JSON, and compares each value within a stated tolerance.
   - `lab check <name>` runs the "fix" part and applies its gate.
   - Every lab also has a CI mode that checks its answer key against real measurements, so labs cannot go stale.
5. Rewrite `README.md` as the path: order of units, the gate for each level, and a progress checklist.

**Check:** `make ci`, plus tool tests for every new mode

**Checkpoint:** `stage 2A: layout and tools`

## Part B. `4-engineering/testing`

Built first, because later units ask learners to write tests that catch bugs.

- **Objective:** write tests that reject plausible wrong implementations, including concurrent ones.
- **Drills**
  1. Turn a vacuous test into one that fails for the right reason.
  2. Convert a sleep-based test to `synctest`.
  3. Write a fuzz target with a round-trip property.
- **Build:** the learner gets a finished `TTLCache` and writes only its tests.
  - `grade -tests` scores them against 10 hidden mutants: off-by-one expiry, lost update, unlocked read, stale overwrite, leaked sweeper, wrong eviction order, zero-value confusion, clock misuse, aliasing of returned data, and a `Close` that does not wait.
- **Debug:** a flaky test suite. Find the three causes: shared state, real time, and order dependence.
- **Topics:** table tests, `t.Parallel`, `t.Cleanup`, `t.Context`, `httptest`, `-shuffle`, `-race` and its limits, coverage and what it misses, `b.Loop`, `Example` tests.
- **Gate:** at least 8 of 10 mutants killed, with no false failure on the correct implementation.

**Checkpoint:** `stage 2B: testing unit`

## Part C. `2-concurrency`

Learners do these units in this order.

### C1. `lifetimes`

- **Objective:** every goroutine has an owner, a stop signal and a way to know it has finished.
- **Drills:** stop a ticker loop; return the first result without leaking the rest; turn a goroutine's panic into its owner's error.
- **Build:** `group`, a small structured-concurrency type.

  ```go
  func WithContext(ctx context.Context) (*Group, context.Context)
  func (g *Group) Go(f func() error)
  func (g *Group) SetLimit(n int)
  func (g *Group) Wait() error
  ```

  1. `Wait` returns only after every started function has returned.
  2. `Wait` returns the first non-nil error, and that error is the context's cause.
  3. At most `n` functions run at once, and `Go` blocks when the limit is reached.
  4. A panic in `f` resurfaces in `Wait`, on the caller's goroutine, with the original value.
- **Mutants:** returns early; last error wins; no cancel; limit off by one; panic swallowed; panic crashes the process.
- **Debug:** a pipeline that returns early on error and strands its senders. The learner finds it with the `goroutineleak` profile, generally available since Go 1.27.

### C2. `channels-select`

- **Objective:** use channels for ownership transfer, and know when a mutex is simpler.
- **Drills:** disable a `select` case with nil; or-done; priority receive.
- **Build:** `Batcher[T]`, which flushes at a maximum size or a maximum delay.
  1. No item is lost, duplicated or reordered.
  2. No batch exceeds the maximum size.
  3. No item waits longer than the maximum delay. Checked in virtual time.
  4. `Close` flushes what remains and waits for the consumer.
  5. A delivered batch is never modified afterwards.
- **Mutants:** timer not reset; final batch dropped; backing array reused; `Close` returns early; sends an empty batch.
- **Debug:** the Kubernetes-style controller whose retry goroutines block forever after shutdown. Source: `git show 4793a54:real-interview-q/kubernetes-cncf.md`. It left 100 goroutines behind with a full queue.

### C3. `sync-atomics`

- **Objective:** protect invariants, not variables, and choose the smallest correct primitive.
- **Drills:** reproduce the recursive `RLock` deadlock and explain it; retryable one-time initialisation (`sync.Once` and `OnceValue` cannot retry); `atomic.Pointer` config swap.
- **Build:** `Cache[K, V].GetOrLoad(ctx, key, load)`.
  1. At most one `load` per key is in flight.
  2. A caller whose context ends returns promptly, without cancelling the load for others.
  3. Errors are not cached.
  4. If `load` panics, every waiter is released.
  5. Capacity is never exceeded.
- **Mutants:** double load; first caller's cancel kills everyone; error cached; waiters stuck after a panic; check-then-act on insert.
- **Debug:** the job-queue deadlock. Source: `git show 4793a54:capstones/job-queue/solution/queue.go`.

### C4. `context`

- **Objective:** make cancellation, deadlines and causes flow correctly through layers.
- **Drills:** classify "the caller gave up" against "our own timeout"; detach work with `WithoutCancel` and a new deadline; release resources with `context.AfterFunc`.
- **Build:** `Fetcher`, a bounded parallel fetch with a per-attempt timeout and jittered retries.
  1. Never more than `n` requests in flight.
  2. The caller's cancellation stops everything, including backoff sleeps.
  3. Only retryable errors are retried, and backoff never overflows or goes negative.
  4. The returned error says whether the caller, the overall deadline or an attempt timeout was responsible.
- **Mutants:** sleeps through cancellation; retries permanent errors; no jitter; loses the cause; one attempt's timeout cancels its siblings.
- **Debug:** the worker pool that ignores context cancellation and panics on `Submit` after `Stop`. Source: `git show 4793a54:real-interview-q/uber.md`, question 3.

### C5. `memory-model`

- **Objective:** prove code race-free by naming the ordering edges.
- **Notes:** built around `go.dev/ref/mem`. Covers goroutine start (which orders) and exit (which does not), channel send, receive and close, the buffered-channel rule for the *k*-th receive, mutexes, `Once`, atomics, and what a racy program may do, including torn interfaces and slices.
- **Drill:** 14 litmus programs. For each, the learner records in `answers.json` whether it is safe and which edge makes it so.
  - Include unsafe publication, double-checked locking, a racy flag, a channel used as a semaphore, `WaitGroup` hand-off, reading after a goroutine "must have" exited, an atomic flag guarding plain data, and a benign-looking counter.
  - The checker compares answers with a key and runs each racy program with `-race` to show the report where one is reachable.
- **Build:** a single-producer, single-consumer ring buffer using atomics, with a comment on each atomic operation naming the edge it provides.
- **Mutants:** plain store to the index; publish before write; capacity off by one; false empty.
- **Debug:** a lazily initialised map read without a lock that "always worked".
- **Gate:** at least 13 of 14 litmus answers correct, *with* the right edge.

**Check for Part C:** `go run ./tools/grade -solutions -count 100` on the five units, 0 survivors

**Checkpoint:** one commit per unit

## Part D. `debug/`

Twelve broken programs. Each directory holds a README with the *symptom only*, the program, a command that shows the problem, and a hidden check. The learner submits a fix, a regression test, and `DIAGNOSIS.md` covering root cause, evidence and why the fix is enough.

Take the originals from commit `4793a54`. The measured symptoms below come from the review and go in the READMEs. The causes go only in `solution/`.

1. **Job queue stops.** Reported as "CI sometimes hangs for 10 minutes". Cause: a lock held while blocked.
2. **Double charge.** 26 of 2,000 trials charged one idempotency key more than once. Cause: check-then-act. (`real-interview-q/stripe.md`)
3. **Breaker opens for no reason.** Failure, 100,000 successes, failure: open. It also admits all 50 probes in half-open. (`real-interview-q/doordash.md`)
4. **Order not filled.** A buy at 30,500 ignores a sell at 30,000. (`real-interview-q/coinbase.md`)
5. **Range scan out of order.** Keys with negative timestamps sort last. (`real-interview-q/cockroachdb.md`)
6. **Limit bypassed.** 50 requests in 60ms against a limit of 5 per minute. (rate limiter)
7. **Memory grows with one key.** 69 MiB for one live entry. (kv-store)
8. **Reads stall during backup.** `Get` blocked for 882ms. (kv-store `Snapshot`)
9. **One client exhausts memory.** 197 MiB from one connection. (mini-redis)
10. **Workers survive cancellation.** Three still alive, then a panic on shutdown. (`real-interview-q/uber.md`)
11. **Corrupted parser output.** New program: tokens alias a reused buffer.
12. **Slow after a refactor.** New program: an allocation regression that only a profile reveals.

Programs 1 and 10 also appear in Part C. Use a different surface there, or point the unit at this directory, so the learner does not solve the same file twice.

**Check:** for all twelve, the original fails its hidden check, the solution passes, and the solution's regression test fails on the original.

**Checkpoint:** `stage 2D: debug collection`

## Part E. `3-runtime` and `4-engineering/profiling`

Each unit has a predict-measure-fix lab run through `tools/lab`.

### E1. `allocation`

- **Predict:** allocation counts for 10 snippets. Include the ones that contradict common advice: `fmt.Fprintln(w, 42)` makes 0; storing a changing `int` in an `any` makes 1; `make([]int, n)` kept local makes 0 for `n=4` and 1 for `n=16`.
- **Build:** `AppendRecord(dst []byte, …) []byte`, a log-line encoder with 0 allocations and correct escaping. Fuzz it.
- **Fix:** a provided parser. **Gate:** allocations per operation cut by at least 90%, output identical.
- **Notes:** stack growth, escape analysis, inlining, size classes, and why reading `-gcflags=-m` alone can mislead.

### E2. `scheduler-netpoller`

- **Predict:** OS thread count for 1,000 goroutines blocked on network reads against 1,000 blocked in system calls; which goroutine runs next; the effect of `GOMAXPROCS` in a container with a CPU limit.
- **Measure:** `runtime/metrics` (`/sched/latencies:seconds`, `/sched/gomaxprocs:threads`), the `threadcreate` profile, and execution traces.
- **Fix:** a server where CPU-heavy requests ruin latency for cheap ones. **Gate:** the cheap requests' p99 falls to at most a quarter of the original, on the same machine and in the same run.

### E3. `gc`

- **Predict:** the next heap goal from live heap, roots and `GOGC`, then check it against `/gc/heap/goal:bytes`; the relative GC cost of `[]T` and `[]*T`, which measured about 2× at 2 million elements.
- **Measure:** a grid of `GOGC` and `GOMEMLIMIT` settings using `/cpu/classes/gc/total:cpu-seconds`.
- **Fix:** a cache holding millions of small pointers. **Gate:** bytes scanned (`/gc/scan/total:bytes`) at least halved, with the same behaviour.
- **Notes:** Green Tea (default since 1.26), assists, the pacer formula, soft limits, and death spirals near `GOMEMLIMIT`.

### E4. `observability`

- **Build:** a slow-request recorder using `runtime/trace.FlightRecorder`. When a request exceeds a threshold, it saves the last few seconds of trace, at most once per interval.
- **Fix:** three unlabelled services, each with one problem: lock contention, a goroutine leak, and GC assist pressure. The learner names the profile or trace view that shows each one and fixes it.
- **Gate:** all three diagnosed with evidence, and the hidden checks pass.

### E5. `4-engineering/profiling`

- **Objective:** make performance claims that survive review.
- **Drills:** spot three invalid benchmarks (dead code, setup included, one sample); read a `benchstat` table; compare two profiles with `-diff_base`.
- **Fix:** a regression introduced by a realistic commit. The learner submits the hypothesis, the profile, the change and a `benchstat` comparison with 10 or more samples.
- **Also:** PGO on a small service, reporting the measured effect honestly, even if it is nothing.
- **Gate:** a statistically significant improvement that meets the lab's ratio, with no other benchmark worse by more than 5%.

**Check for Part E:** `make labs` runs every lab's CI mode and all answer keys hold.

**Checkpoint:** one commit per unit

## Part F. `4-engineering/http-service`

- **Objective:** build a service that behaves well when its clients and dependencies do not.
- **Service:** `GET /quote/{symbol}` returns a price from an unreliable upstream. The upstream is provided as a controllable fake that can be slow, hang, fail or return bad data.
- **Requirements**
  1. `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` and a header size limit are set and justified.
  2. Request bodies are limited, and oversized ones get 413.
  3. Upstream calls use a shared, configured `http.Client` with per-attempt and overall deadlines. Bodies are always closed.
  4. Identical concurrent lookups are collapsed, reusing the cache from C3.
  5. Beyond a concurrency limit, requests get 503 with `Retry-After` immediately.
  6. Logs use `slog` with a request ID, and metrics cover rate, errors, duration and in-flight count.
  7. pprof and metrics are on a separate admin listener.
  8. On SIGTERM: fail readiness, stop accepting, drain within a deadline, then close dependencies. In that order.
- **Failure tests** (provided, and run against a real process)
  - Slow-header clients are cut off, and normal clients are unaffected.
  - Upstream hangs: requests end at their deadline, and goroutines return to baseline.
  - Ten times the allowed load: goroutines and memory stay bounded, and accepted requests stay within the latency target.
  - SIGTERM under load: no accepted request fails.
  - A handler panic affects only its own request.
- **Mutants:** no `ReadHeaderTimeout`; default client; unbounded queue instead of shedding; dependencies closed before the drain; leaked response body; readiness never fails.
- **Gate:** all failure tests pass 20 times in a row under `-race`.

**Checkpoint:** `stage 2F: http service`

## Part G. `1-language`

Built last because it matters least for closing the gap, but learners take it first.

### G1. `values-memory`

- **Drills:** predict aliasing after `append`; stop a sub-slice pinning a large array; iterate runes safely over invalid UTF-8.
- **Build:** a generic ring buffer with `All() iter.Seq[T]`. It clears freed slots so removed elements can be collected, checked with `weak.Pointer`.
- **Mutants:** slot not cleared; wrap-around off by one; `All` ignores early stop; exposes its backing array.
- **Debug:** link to `debug/11`.

### G2. `methods-interfaces`

- **Drills:** detect a typed nil; fix a method-set compile error for the right reason; choose value or pointer receivers for five types.
- **Build:** composable `io.Reader` wrappers (limit, count, checksum) that follow the full `io.Reader` contract, including `n > 0` with an error, and preserve `io.WriterTo` where possible.
- **Check with:** `testing/iotest` as well as the mutants.
- **Mutants:** drops data returned with `io.EOF`; returns `0, nil` forever; counts attempted bytes; off by one at the limit.

### G3. `failure`

- **Drills:** wrap or hide an error at an API boundary; `errors.AsType`; `errors.Join` with cleanup errors; keep the original panic value.
- **Build:** `Transaction`, which runs steps and undoes completed ones in reverse on failure or panic. It reports both the original failure and any undo failures, and `errors.Is` works for all of them.
- **Mutants:** wrong undo order; undo error hides the cause; panic swallowed; undoes a step that never ran.

### G4. `generics-iterators`

- **Drills:** fix a constraint that rejects `type UserID int`; decide between an interface and a type parameter in four cases; write an iterator that releases its resource on early `break`.
- **Build:** `SortedMap[K, V]` with `All`, `Range(lo, hi)` and `Backward` iterators, plus a merge of two iterators using `iter.Pull`. Include one generic method, a Go 1.27 feature, and explain why it cannot satisfy an interface.
- **Mutants:** ignores `yield` returning false; `iter.Pull` never stopped; range end inclusive; custom comparison ignored.

**Check for Part G:** 0 survivors, `-count 20` clean

**Checkpoint:** one commit per unit

---

## Exit gate

```sh
make ci
go run ./tools/grade                        # 0 survivors, at least 4 mutants per unit
go run ./tools/grade -solutions -count 100  # no flakes
make labs                                   # every lab answer key still true
```

- [x] All units in parts B, C, E, F and G meet the unit checklist.
- [x] All 12 debug programs behave as described.
- [x] `core-topics/` contains only module 13, waiting for Stage 3.
- [x] A cold read-through from `README.md` works: every link and command is valid in a fresh clone.
- [ ] One unit was attempted using only its stub and notes, without the solution, and passed. Record which. *Not done.* Whoever wrote the solutions cannot do this. It needs a learner, or a session that has not seen them. Stage 3, part E asks for the same.

---

## Progress log

Update this whenever a session stops.

- [x] A. Structure and tools. Commit: `24b069d` (moves), `b46d48e`
- [x] B. Testing. Commit: `f9623ca`
- [x] C1. lifetimes. Commit: `1155146`
- [x] C2. channels-select. Commit: `a5b5177`
- [x] C3. sync-atomics. Commit: `0aafe9f`
- [x] C4. context. Commit: `5f1d96c`
- [x] C5. memory-model. Commit: `012cd3f`
- [x] D. debug. Commit: `82093a6`
- [x] E1. allocation. Commit: `2070afc`
- [x] E2. scheduler-netpoller. Commit: `9dcd326`
- [x] E3. gc. Commit: `7c3656e`
- [x] E4. observability. Commit: `87aa185`
- [x] E5. profiling. Commit: `530fadc`
- [x] F. http-service. Commit: `8e82450`
- [x] G1. values-memory. Commit: `8d6d1ba`
- [x] G2. methods-interfaces. Commit: `11d9941`
- [x] G3. failure. Commit: `ce0d74b`
- [x] G4. generics-iterators. Commit: `54ffb6e`

**Notes for the next session:** see "Handoff out". The work was done in one session, on 2026-12-24 and 25.

---

## Handoff out (fill in at the end)

Stage 3 reads this section first.

- **Finished on / final commit:** 2026-12-25, branch `stage-2-skill-path`. The last change of code is `ea18fc6`; this section was filled in after it.
- **Exit gate output,** with go1.27.5 on linux/amd64:

  ```
  make ci                                exit 0, 6m30s, from a clean clone
    grade: 52 units, 0 failing solutions, 288 mutants, 288 killed, 0 survivors, 0 spec errors, 23 broken programs
    mdcheck: 22 programs run, 0 failed, 100 fragments skipped, 0 broken links
    make labs: 7 answer keys, 0 answers out of date
  make vuln                              no vulnerabilities found
  make soak (solutions 100 times)        exit 0 for every level, 35 minutes in total
  ```

  Levels 3 and 4 failed the first soak: three checks failed once each in 100 runs. Two measured speed while other suites used the CPU, and one had limits of 250 ms for work that has nothing to do with time. After `ea18fc6`, both levels passed. The other levels passed at `c2c6538`, and nothing in them has changed since.

- **Totals:** 16 units (`grade` counts each part of a unit), 288 mutants, 7 labs and quizzes with 72 questions, 12 programs in `debug/` and 11 more broken programs inside the units.
- **Changes from this plan, and why:**
  - *`grading/` instead of `grade.json` beside the exercises,* by decision of the owner. `grading/P.json` says how the directory `P` is graded, and `grading/P/` has the hidden checks, whole-file mutants and pristine copies of broken programs. Answer keys of labs are `grading/P.key.json`. So the unit template has no `mutants/` and no `grade.json`.
  - *All topics of `notes-from-review.md` are covered,* by decision of the owner. That file says where.
  - *`debug/01` and `10` are used by `sync-atomics` and `context`.* Units without a broken program of their own have a `debug/README.md` that points to a fitting one in `debug/`: `values-memory` 11, `methods-interfaces` 09, `failure` 03, `generics-iterators` 04, `http-service` 02 and 09.
  - *The runtime units have `lab/` and `fix/`* where the others have `drill/` and `debug/`. `observability` has `services/`. The four mutants per unit are counted over all of its parts.
  - *The litmus drill and two quizzes run through `tools/lab`.* A question can be answered by a measurement or, if none is possible, by the key. The measurement then still checks the evidence, such as the race reports.
  - *E2, one gate in numbers:* measured from the time at which a request was *due*. Measured from the time at which it was sent, the problem is invisible.
  - *E3, collection counts:* `/gc/scan/heap:bytes` is the gate, as planned, and the texts say that it is no measure of the cost.
  - *E5, "no other benchmark worse by more than 5%":* the learner shows this with `benchstat`. The grader allows 40%, because it shares the machine with other work.
  - *PGO* saved 47% on the small program, because that program is nothing but interface calls. `solution/PGO.md` says why nobody should expect that elsewhere.
  - *E1, the count for `append`:* 9 allocations for 1,000 elements. The first arrays are on the stack now.
  - *`make try`, `tests`, `debug`, `predict`, `measure` and `check`* replace `make exercise` and `make capstone`.
  - *CI* runs `make check-repo` and `make grade` as two parallel jobs. Together they are `make ci`. The nightly soak runs one job per level.
- **Units weaker than the checklist asks, and what is missing:**
  - Nobody has worked through a unit without knowing the solution. The wording of the contracts is therefore untested on a reader.
  - The labs of `gc`, `scheduler-netpoller` and `observability` have been measured on one machine (8 CPUs, WSL2). The tolerances are wide, but a machine with 2 CPUs has not been tried.
  - `internal/claims/` covers the statements that can be tested cheaply. Statements about history ("since Go 1.x") rely on the release notes that they link to.
- **Components worth reusing in Stage 3:** `group` (C1), `Cache` (C3), slow-request recorder (E4), HTTP shutdown sequence (F), and: `fetch` (C4) with its layered time limits, `batcher` (C2) for group commits, `logline` (E1), `transaction` (G3), and the way in which `http-service/build/process_test.go` starts the test binary as a real process, so that the grader's overlay applies to it.
- **Tool changes since Stage 1:** `grade` finds specs in `grading/`, and has `-tests`, `-debug`, `-hints` and `-min-mutants`. A spec can have `fix` (a broken program with a hidden check, a regression test and a report), `pass` (the learner writes the tests), `repeat` (several processes), `noRace`, and `exclusive` (runs while no other suite does, for measurements of speed). New: `lab`, `newunit`, and link checking in `mdcheck`.
- **New traps worth knowing:**
  - **Time passing in a `synctest` bubble orders nothing.** A read before a timer's write is a race. Use an atomic.
  - **The clock of a bubble stops when its main function returns.** Goroutines that only sleep then count as leaked.
  - **`&x` in a branch moves `x` to the heap for every call,** also for those that do not take the branch.
  - **`go vet` and `golangci-lint` see stubs.** Tests of code that panics look unreachable to them, see `.golangci.yml`.
  - **Measure before you write a number down.** Several figures, symptoms and even reference solutions in this stage were wrong at first, and only running them showed it.
  - **A single pass proves little.** The three checks above had passed several times before the soak found them.
- **Open questions for the owner:**
  - `grading/` is visible to anybody who looks. Is that enough, or should the answers be on a branch of their own?
  - The labs take about 43 seconds of `make ci`. If CI becomes too slow, they could run at night only.
