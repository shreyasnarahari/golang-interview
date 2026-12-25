# Stage 3 (Later): reach expert level

- **Branch:** `stage-3-expert`
- **Depends on:** Stage 2 exit gate ([2-next.md](2-next.md))
- **Status:** built. The final audit (Part E, 1 to 3) is open, because it needs a session that has not built the units

Stages 1 and 2 teach skills one at a time. This stage asks the learner to combine them: build a system that must not lose data, prove it, make it fast, and defend the design. It also adds the last specialist units and turns the interview material into an optional track.

---

## Kickoff prompts

**First session**

> Read `plan/3-later.md` in full, then "Handoff out" in `plan/2-next.md`. Confirm the Stage 2 exit gate still passes before changing anything. Then carry out milestone A1 on a new branch `stage-3-expert`. Commit at each checkpoint. Do not push. Update the progress log when you stop.

**Every later session**

> Read `plan/3-later.md`, including its progress log. Continue Stage 3 on branch `stage-3-expert` with the next unfinished item. Do one milestone or unit, run its check, commit, update the progress log, then stop and report.

---

## Handoff in

### What Stage 2 left you

- Units under `1-language/`, `2-concurrency/`, `3-runtime/` and `4-engineering/`, each graded with mutants.
- `tools/grade` (including `-tests` and `-debug`) and `tools/lab`.
- Reusable components: `group`, `Cache`, the slow-request recorder, and the HTTP shutdown sequence.
- Still in the old layout: `capstones/`, `real-interview-q/` and module 13.

If "Handoff out" in Stage 2 is empty or its gate fails, stop and finish Stage 2.

### Why the old capstones are replaced

They are four small, separate packages. None can be run as a program, none writes to disk, and none forces a difficult trade-off. Their specs also describe the design, so the learner follows instructions instead of making decisions.

### Decisions already made

1. One system grows through five milestones. Each milestone makes an earlier decision harder.
2. Specs give invariants and failure conditions. They never describe the design.
3. The learner keeps a design log. Decisions are part of the grade.
4. Standard library only in the system itself. Test-only dependencies are allowed if justified.
5. Company names are dropped from the interview track. Attribution cannot be verified.
6. Replication is a stretch goal and not part of the gate.

### Out of scope

Consensus protocols, distributed deployment, cloud infrastructure, and UI.

### Traps

- **Killing a process does not test power loss.** After `kill -9`, the operating system still writes its cached pages. A missing `fsync` will pass that test. You need a fake filesystem that discards unsynced data as well.
- **A failed `fsync` cannot simply be retried.** The kernel may already have dropped the data, so a later success proves nothing. The store must stop accepting writes.
- **Creating or renaming a file also needs its directory synced.**
- **Closed-loop load tests hide latency.** If the client waits for each reply before sending the next request, slow periods are under-counted. Use a fixed arrival rate and measure from the intended send time.
- **A test harness can be wrong too.** Prove each one catches a planted bug before trusting a pass.

---

## Part A. `5-systems/store`: one evolving system

A networked key-value store that keeps its promises when things fail.

```
5-systems/store/
├── SPEC.md           # invariants and failure conditions, no design hints
├── DESIGN.md         # the learner's decision log (template provided)
├── m1-core/ … m5-performance/   # stub, tests, gate and mutants for each milestone
├── cmd/stored/       # a real server binary
├── cmd/loadgen/      # open-loop load generator
├── harness/          # crash, fault and history-checking tools
└── solution/
```

Each milestone starts from the learner's own previous one. The reference solution for milestone *n* is available as a starting point for anyone who is stuck.

### A1. Core

- **Scope:** `Get`, `Set`, `Delete`, `CompareAndSwap`, TTLs, and ordered iteration over a key range.
- **Invariants**
  1. Every history of concurrent operations on a key is linearizable.
  2. An expired key is never visible, and expiry never removes a newer value.
  3. Memory is proportional to live data, not to the number of operations.
  4. Iteration sees a consistent snapshot and does not block writers for its whole duration.
- **Checks**
  - A model test compares random operation sequences with a simple map.
  - `harness/history` records concurrent histories and checks linearizability per key. Write a small checker, or use a test-only library.
  - A memory test runs a million overwrites.
- **Mutants:** lost update in `CompareAndSwap`; stale read after write; iterator sees half an update; expiry race; unbounded expiry index.

### A2. Network server

- **Scope:** a RESP2 subset that the real `redis-cli` can use, with pipelining.
- **Invariants**
  1. Any byte sequence produces a valid reply or a clean close, never a panic.
  2. Memory per connection is bounded, whatever the client sends or fails to read.
  3. Replies to pipelined commands arrive in order.
  4. On shutdown, every command already received is answered or was never executed.
  5. Beyond the connection limit, new clients are refused with an error and existing ones are unaffected.
- **Checks:** a fuzz target for the parser, slow-reader and slow-writer clients, a client that never sends a newline, shutdown under pipelined load, temporary `Accept` errors, and a `redis-cli` smoke test that is skipped if the tool is missing.
- **Mutants:** unbounded bulk length; no write deadline; reply written after a failed execute; drain skipped; accept loop exits on a temporary error.

### A3. Durability

- **Scope:** a write-ahead log, snapshots, log truncation and recovery.
- **Invariants**
  1. **An acknowledged write is never lost**, under the documented sync policy.
  2. A torn final record is detected and discarded. The store opens normally.
  3. Corruption in the middle of the log is reported, never skipped silently.
  4. Recovery gives the same state whether or not a snapshot was in progress.
  5. After a failed sync, no further write is acknowledged.
- **Design questions the learner must answer in `DESIGN.md`**
  - What does each sync policy promise, and to whom?
  - How does group commit affect latency and throughput?
  - When is it safe to delete an old log file?
  - What happens when the disk is full?
- **Mutants:** acknowledges before syncing; no checksum; directory not synced; truncates before the snapshot is durable; retries after a failed sync; ignores a short write.

### A4. Failure testing

The learner builds the evidence that A3 works.

- **Fault filesystem:** an interface over file operations with a fake that can return short writes, sync failures and disk-full errors, and can **drop everything not synced**.
- **Crash harness:** runs the real binary, writes continuously, kills it at random points, restarts it, and checks that every acknowledged write is present.
- **Bit-flip test:** changes random bytes in the log and requires detection.
- **Gate**
  1. 1,000 simulated power losses and 200 real process kills with no acknowledged write lost.
  2. The harness catches all six A3 mutants. A harness that misses one is not finished.
  3. Every failure prints a seed that reproduces it.

### A5. Performance

- **Scope:** measure, find the limit, improve it, and prove it.
- **Work**
  1. `cmd/loadgen` sends at a fixed rate and reports latency percentiles from the intended send time.
  2. Record a baseline: a throughput and latency curve up to saturation.
  3. Find the bottleneck with profiles and traces. Write the hypothesis *before* the change.
  4. Make two improvements the evidence supports, for example group commit, sharded locks, buffer reuse or fewer pointers.
  5. Try PGO and report the measured effect.
- **Gate**
  1. At least twice the baseline throughput at the same p99, or the same throughput at half the p99. Same machine, same sync policy.
  2. `benchstat` output with 10 or more samples supports each claim.
  3. All A1–A4 checks still pass.
  4. One attempted improvement that did *not* work is written up.

### Stretch: replication

Asynchronous leader-to-follower log shipping. State exactly which writes can be lost on failover, and show it with a test.

### Design defence

`5-systems/store/DEFENCE.md` holds 20 questions and a scoring rubric. Examples:

- Show the exact line after which a write is safe. What if the machine dies one instruction earlier?
- Which operations hold which locks, and in what order? What would break if that order changed?
- What would you change for values of 10 MB? For ten million keys? For 90% writes?
- Which of your guarantees come from the Go spec, and which from current runtime behaviour?
- What is the weakest part of this system, and how would you find out if it failed in production?

Score each answer 0–3: wrong, recalled, reasoned, or reasoned with evidence from the learner's own system. **Pass: 45 of 60, with no zero on a durability or concurrency question.**

The file also includes a prompt for running the defence as a mock review with a person or with Claude. The examiner asks follow-ups and must request evidence.

**Checkpoints:** one commit per milestone, then `store: defence and rubric`

---

## Part B. `5-systems/independent`: a project with no solution

The learner chooses, designs and ships one system. There is no reference solution, so the rubric and process matter most.

- **Suggested projects**
  - A TCP or HTTP load balancer with health checks and connection draining.
  - A durable job scheduler with leases, retries and a dead-letter queue.
  - A log shipper that survives slow and failing destinations.
  - A query engine over compressed column files.
  - A static analyser that finds one real class of Go bug, built on `go/analysis`.
- **Deliverables**
  1. A design document, reviewed *before* implementation: requirements, invariants, alternatives rejected, failure modes.
  2. The implementation, with tests that include at least 8 self-written mutants, all killed.
  3. Failure tests for every failure mode in the design.
  4. A performance report using the A5 method.
  5. A retrospective on what the design got wrong.
- **Rubric** (0–3 each): correctness under concurrency, failure handling, API quality, test strength, performance evidence, operability, clarity of design, and honesty about limits. **Pass: 18 of 24, with nothing at 0.**
- **To build in this stage:** the brief, the design template, the rubric, a review checklist, and one *worked example* of a design document and its review. Do not build a solution to any suggested project.

**Checkpoint:** `independent project: brief, templates, rubric`

---

## Part C. Remaining units

These use the Stage 2 unit template and checklist.

### C1. `4-engineering/api-design`

- **Drills:** review five small APIs and name the flaw in each; make a zero value useful; decide what to export.
- **Build:** evolve a published package through three requirement changes without breaking callers. A provided set of old client programs must still compile and pass.
- **Topics:** small interfaces defined by consumers, options against config structs, returning concrete types, error contracts, documenting concurrency safety, deprecation, `//go:fix inline`, and `Example` tests as documentation.
- **Gate:** the old clients still build, and a rubric review of the final API passes.

### C2. `4-engineering/modules`

- **Drills:** predict the version Minimal Version Selection picks for four graphs; publish a `/v2`; use a workspace without letting it change release builds.
- **Build:** split a program into two modules, release both to a local file-based proxy, and retract a bad version.
- **Topics:** `go.sum`, `tool` directives, `govulncheck`, reproducible builds, build tags, `go:embed`, and vendoring.
- **Gate:** a script builds a consumer from a clean module cache using only the local proxy.

### C3. `4-engineering/unsafe-cgo`

Replaces module 13.

- **Drills:** the valid `unsafe.Pointer` patterns; find the invalid one with `checkptr`; use `runtime.Pinner` and `cgo.Handle`.
- **Build:** a zero-copy record reader over a byte slice, with a safe public API. Then a cgo wrapper around a small C library that batches calls.
- **Checks:** fuzzing with `-race` and `-asan`, plus a test that no returned view outlives its buffer.
- **Gate:** benchmarks justify the `unsafe` version, or the learner recommends not using it. Both are valid answers.
- **Afterwards:** delete `core-topics/`. Reflection and struct tags are covered by `1-language/methods-interfaces` already.

### C4. Additions to existing units

- `3-runtime/observability`: PGO in a build pipeline, and continuous profiling.
- `1-language/generics-iterators`: designing a generic package API, and when not to.
- `4-engineering/http-service`: `encoding/json/v2` defaults, `os.Root` for file access, and `database/sql` pool settings with context.

**Checkpoint:** one commit per unit

---

## Part D. `interview/`: the optional track

Move here only after the core path is finished. Nothing in the core path may link to it as a requirement.

```
interview/
├── README.md          # how to use it, and that it is optional
├── patterns/          # prompt + failing test, timed, answers elsewhere
├── code-review/       # flawed solutions to critique
├── system-design/     # the three existing walkthroughs, corrected
├── recall/            # question banks with answers separated
└── answers/
```

1. **`patterns/`:** organise by problem, not company. Each has a prompt, a failing test, a time limit and three follow-ups.
   - From `google.md`: fan-out with cancellation, LRU cache with TTL.
   - From `uber.md` and `bytedance.md`: rate limiter, worker pool.
   - From `stripe.md`: idempotent requests, error taxonomy.
   - From `doordash.md`: circuit breaker.
   - From `kubernetes-cncf.md`: reconcile loop with a de-duplicating queue.
   - From `twitch.md` and `cloudflare.md`: broadcast with slow consumers, buffer pool.
   - From `cockroachdb.md`, `hashicorp.md` and `coinbase.md`: sortable keys, versioned reads, state broadcast, order matching.
   - From `amazon.md`, `datadog.md`, `microsoft.md` and `meta.md`: retry with jitter, metrics registry, testable service, struct layout.
   - Every answer must pass `grade`. Do not carry over an old solution without its own mutants.
2. **`code-review/`:** ten flawed programs with a 15-minute limit. The learner lists the defects by severity, and a key scores the list. Do not reuse programs from `debug/`.
3. **`recall/`:** split the 224 question-bank entries into questions and answers. Drop duplicates and anything the units now teach better. Every answer must agree with `internal/claims/`.
4. **`system-design/`:** update links to point at Part A and the Stage 2 units.
5. **Anki export:** read from `recall/`, and escape and format code correctly.
6. **Delete:** `real-interview-q/`, and `capstones/` once Part A replaces it.

**Check:** `grade` passes on all patterns, and no file in the core path links into `interview/` as a requirement.

**Checkpoint:** `interview: optional pattern-based track`

---

## Part E. Final audit

Do this in a **new session** with no memory of building the units.

1. Clone the repo fresh and follow `README.md` as a learner would. Record every point of confusion.
2. Attempt one unit from each level without opening the solution. Compare the result with the reference.
3. Add new mutants: at least two per unit, written *without* reading the existing ones. If more than 10% survive, strengthen the suites and repeat.
4. Check every technical claim against the current Go release and update version labels.
5. Add a scheduled CI job that runs everything against the next Go release candidate, so stale claims show up early.
6. Compare the result with the five areas in the original goal: language, concurrency, runtime, engineering and synthesis. Write down what is still weak.
7. Finish `README.md`: who it is for, what it proves, what it does not, and the evidence behind each statement.
8. Delete `plan/` once its open items are closed or moved to issues.

---

## Exit gate

```sh
make ci
go run ./tools/grade                          # 0 survivors
go run ./tools/grade -solutions -count 100    # no flakes
make store-crash                              # 1,000 power losses + 200 kills, no acknowledged write lost
make labs
```

- [x] The A4 harness catches every A3 mutant.
- [x] The A5 improvements are supported by data, and the failed attempt is written up.
- [x] The defence and project rubrics were each tried once on real work.
- [x] `core-topics/`, `capstones/` and `real-interview-q/` are gone.
- [ ] The final audit ran in a separate session, and its findings are fixed or recorded.

---

## Progress log

Update this whenever a session stops.

- [x] A1. Core. Commit: `ad0e7fc`
- [x] A2. Network server. Commit: `38d3fd4`
- [x] A3. Durability. Commit: `d8e58ac`
- [x] A4. Failure testing. Commit: `fd20a7b`
- [x] A5. Performance. Commit: `84f8666`
- [x] A. Defence and rubric. Commit: `84f8666`
- [x] B. Independent project. Commit: `609d9ab`
- [x] C1. api-design. Commit: `e69cb40`
- [x] C2. modules. Commit: `2ba4524`
- [x] C3. unsafe-cgo. Commit: `8b6a073`
- [x] C4. Additions. Commit: `51ce4a5`
- [x] D. Interview track. Commit: `22549da`
- [ ] E. Final audit. Items 4 to 7 are done (`6a79ce1` and the handoff below). Items 1, 2, 3 and 8 are open.

**Notes for the next session: the final audit**

Start a session without any memory of building this, and give it this prompt:

> Do the final audit in `plan/3-later.md`, Part E, items 1 to 3. You have not built these units, and that is the point: do not read "Handoff out" before you have finished. Clone the repository into a new directory, and follow `README.md` as a learner would. Write down every point of confusion. Then do one unit from each level without opening `solution/` or `grading/`, and compare. Then write at least two new mutants for each unit from its contract alone, without reading the existing ones, and add those that survive to the specs, with a stronger test. Report how many survived. If it was more than 10%, repeat it.

The units to be most suspicious about are named under "Known weak spots" below.

---

## Handoff out

For whoever maintains the repo next.

- **Finished on / final commit:** 2026-12-25. The gate and the soak ran at `ef57a0c`. After that, `tools/grade` changed (`39170c7`, with its own test), and two suites got one test each that does not depend on luck (`modules/build`, `api-design/drill/queue`). Those parts were graded again. The audit by a fresh session is open.
- **Exit gate output,** with go1.27.5 on linux/amd64:

  ```
  make ci                                exit 0, from a clean clone
    grade: 85 units, 0 failing solutions, 508 mutants, 508 killed, 0 survivors, 0 spec errors, 24 broken programs
    make labs: 10 answer keys, 0 answers out of date
    make store-crash: 1,000 simulated runs and 200 real kills, no acknowledged write lost
  make vuln                              no vulnerabilities found
  grade -solutions -count 100            exit 0, 94 minutes: 85 solutions, no flaky test
  ```

- **Totals:** 19 units on levels 1 to 4, the store with five milestones, the independent project, 18 interview patterns and ten programs for review. 508 mutants, 10 labs and quizzes with 118 questions, 24 broken programs to repair, 130 recall questions.
- **Changes from this plan, and why:**
  - *The milestones of the store are packages that import each other by their path.* So M3 runs on the learner's own M1, and the grader swaps in the references. `daemon/` and `harness/` are given.
  - *The fake file system is an exercise of M4, and the tests of M3 already need one.* They use the reference in `solution/m4-failure/`, and the README says not to read it.
  - *A load generator is part of M5* (`m5-performance/load`), with tests in virtual time that reject a closed loop.
  - *`throughput/` grades M5 against a simulated disk* on which each sync takes 4 ms. The factor of two on real hardware is a matter for the report.
  - *A learner may split code over other files than the reference.* `grade` replaces whole directories. A spec can also run a suite in another directory (`dir`), and in a unit in which the learner writes tests, they are first judged with the reference code and then run against the learner's own.
  - *The defects in `code-review/` are proved by tests*, which run with `make claims`.
  - *C2 has three reports instead of a broken program*, because the usual mistakes with modules are not in a program.
  - *Replication (stretch goal) was not done.*
  - *`make next`* runs everything with the newest version of Go. CI does that every week.
- **The defence and the project rubric** were each tried once on the reference store, by its author: 50 of 60, and 18 of 24. That tests the questions and the scale, and is no independent judgement. It found a real mistake, a limit of 128 MiB per client that should have been 2.
- **Known weak spots:**
  - *Some tests may reject a broken variant only most of the time.* The soak repeats correct solutions, and says nothing about that. CI found one such test (`modules/build`, `no-lock`), and grading four times with only 2 CPUs per run found another (`api-design/drill/queue`, `snapshot-without-lock`). Both are certain now. The survey covered `4-engineering`, `5-systems` and `interview`, seven times each. Levels 1 to 3 and `debug/` have not been surveyed. How to do it: `taskset -c 0-1 make grade U=2-concurrency`, several times.
  - Nobody but the author has worked through any of this. That is what the audit is for. All mutants are by the author of the tests, too.
  - The tests of the store assume that data goes through `vfs.FS`, and that a file grows when a key is set. A design that allocates its log in advance fails `TestTornRecord` for no good reason.
  - `TestPowerLossWhileRecovering` tries 24 × 8 pairs of failures with 20 seeds. A design with many more operations per write needs higher limits.
  - The performance numbers are from one laptop with a virtual disk, and other work was running on it from time to time. The method is in the report.
  - The keys of `code-review/` were checked by tests only for the worst defects of each program.
  - The answers in `recall/` were read once against the claims, and five needed a correction. There may be more.
  - Three checks need a machine without other work: `scheduler-netpoller/fix` (the mutant `one-at-a-time`), `testing/build` (`lost-update`, rarely) and `throughput`. On a machine on which another program used all CPUs, the first survived in most runs, with 1.27.5 and with 1.28rc1 alike. CI gives each level a machine of its own.
- **Of the five areas in the goal,** language, concurrency and runtime are well covered, and each statement has a test or a source. *Engineering* lacks work in a large code base that somebody else has written: reading it, changing it, reviewing a real pull request. *Synthesis* is only as good as the independent project, and nobody checks that but a person. Not covered at all: distributed systems, observability beyond one process, and working with a team.
- **Claims to re-check at the next Go release** (`make next` with go1.28rc1 did this on 2026-12-25):
  - All claims, all answer keys of the labs, the tools and the crash tests pass with go1.28rc1. In the first run of `grade`, on a busy machine, one solution failed and two broken variants survived. The cause of the first was a mistake in a test of `m2-server`, which is corrected. All three pass now, on a quiet machine.
  - `go vet` of 1.28 has a new check for a missing `Scanner.Err`. It found a defect that was planted on purpose in `interview/code-review/02-import`. That defect was taken out, because the exercise says that `go vet` finds nothing.
  - The next ones to look at: the cost of a cgo call and the limits of `checkptr` (`unsafe-cgo/quiz`), the defaults of `encoding/json/v2` (`internal/claims/http_test.go`), and everything marked **[implementation, Go 1.27]**.
- **What a learner who finishes this can do, and the evidence:** see "What it proves, and what it does not" in [`README.md`](../README.md).
