# Stage 1 (Now): make what exists trustworthy

- **Baseline:** commit `4793a54`, verified with go1.27.2 on linux/amd64
- **Branch:** `stage-1-trust`
- **Depends on:** nothing
- **Next stage:** [2-next.md](2-next.md)
- **Status:** done, not pushed. See "Handoff out" at the end.

This stage adds no new curriculum. It makes tests reject wrong answers, fixes reference code that is wrong, corrects false statements, and builds the grading tool that Stages 2 and 3 rely on.

---

## Kickoff prompt

Paste this into a fresh session. Edit it first if you disagree with any decision below.

> Read `plan/1-now.md` in full and carry out Stage 1. Work on a new branch `stage-1-trust`. Do the work packages in order, run each package's check before moving on, and commit at each checkpoint. Do not push. Do not start Stage 2 work. If a check cannot pass as written, stop and tell me why instead of weakening the check. When the exit gate passes, fill in "Handoff out" at the bottom of the file and report the results.

---

## Handoff in

### Why this stage exists

A review on 2026-12-24 ran everything in the repo. The findings that matter here:

- `make race`, which is CI's own test step, hung for 10 minutes and failed. The job-queue reference solution deadlocks.
- Wrong implementations passed the tests of 12 of the 14 exercise modules tried (01–04, 06–15). Only module 15 rejected one reliably. Module 07 accepted an unlocked counter in 118 of 200 runs.
- Nine bugs planted in the four capstone solutions all passed, including with `-race -count=3`.
- About 50 statements in the notes and question banks are wrong or out of date. Some were introduced by an earlier "fix".

### Repo facts

- One module, `golang-interview`, with `go 1.24` in `go.mod` and no dependencies. `practice-go/` is a second, orphaned module.
- `core-topics/NN-*/` holds `README.md`, `exercises/` (stubs that panic), `solutions/`, `question-bank/` and `resources.md`. Modules 05, 11, 12 and 14 also have `lab/`.
- `capstones/{rate-limiter,kv-store,job-queue,mini-redis}/` hold a stub, tests and `solution/`.
- Test files are duplicated between stub and solution directories. The kv-store copies have already drifted apart.
- Below, `07/` means `core-topics/07-concurrency-patterns-sync-package/`, and so on. `hard.md`, `medium.md`, `easy.md` and `real-interview-q-a.md` are in that module's `question-bank/`.

### Decisions already made

1. Minimum Go version becomes **1.27**. The tests need `testing/synctest`, and `go vet` in 1.27 rejects newer standard-library symbols under an older `go` line.
2. **One test suite per unit**, kept beside the stub. The solution is graded by swapping it in with `go test -overlay`. This was prototyped and works.
3. Standard library only for learner code. Tool dependencies are allowed.
4. Reference solutions stay in the tree.
5. Directory names and module numbers do not change in this stage. Stage 2 moves them.
6. The capstones get correctness fixes only. Stage 3 replaces them, so do not polish them.

### Out of scope

New units, the directory restructure, new labs, new capstones, rewriting interview solutions, and prose rewrites beyond the listed corrections.

### Traps found while prototyping

- **`synctest` cannot see a mutex deadlock.** Goroutines blocked on `sync.Mutex` or on network I/O are not "durably blocked", so `synctest.Wait` hangs. Use a real-time timeout for those tests.
- **Three existing tests assert the quota bug.** `TestTokenBucketEvictIdle`, `TestSlidingWindowEvictIdle` and `TestSweeperEvictsIdleKeys` will fail once the rate limiter is right. Change the tests, not the fix.
- **A build failure is not a killed mutant.** The tool must tell them apart.
- **Hand corrections have gone wrong before.** Back a correction with a test wherever it can be tested.

### Baseline check

```sh
git status --short                 # only plan/ should be listed
go version                         # go1.27.x
make ci                            # passes
git show 4793a54 --stat | head -3  # the baseline commit exists
```

---

## Work packages

### WP0. Branch

1. Create `stage-1-trust` from `main`.
2. Commit `plan/` on its own.

**Checkpoint:** `plan: add stage plans`

### WP1. Toolchain

1. Run `go mod edit -go=1.27`.
2. Run `go fix ./...`. The trial run produced 48 hunks, stayed gofmt-clean and kept the solution tests green. Review the diff. Leave any `b.N` loops the notes discuss until WP6.
3. Replace `.golangci.yml` with a v2 config. The current file is v1 and golangci-lint 2.16 refuses to load it. `golangci-lint migrate` converts it.
4. Resolve the 9 issues the migrated config reported:
   - `SA4000` on repeated `Allow("a")` calls in the rate-limiter tests: rewrite as a loop.
   - `SA4023` in module 04 and `SA5002` in the preemption lab: intentional, so add a `//lint:ignore` with a reason.
   - Unused `heapSink` in `05/solutions/`: delete it. The plain `return &UserData{…}` passes the tests without it.
5. Fix `make lint` (`Makefile:47`). Its `exit 0` runs in a subshell, so the linter is still called when it is missing. It should fail with an install hint.
6. Pin `golangci-lint` and `govulncheck` to exact versions, through `tool` directives or a pinned CI install.

**Check:** `go vet ./... && go build ./... && make lint && make test`

**Checkpoint:** `toolchain: go 1.27, lint v2, modernizers`

### WP2. The grading tool, `tools/grade`

**Purpose:** prove that every solution passes its suite and that every known-wrong implementation fails it.

Each unit gets a `grade.json`, with paths relative to the unit directory:

```json
{
  "package": "./exercises",
  "replace": {"exercises/p07_sync_patterns.go": "solutions/p07_sync_patterns.go"},
  "count": 3,
  "timeout": "30s",
  "mutants": [
    {
      "name": "counter-without-lock",
      "file": "solutions/p07_sync_patterns.go",
      "old": "c.mu.Lock()\n\tdefer c.mu.Unlock()\n\tc.val++",
      "new": "c.val++",
      "why": "unsynchronised write"
    },
    {
      "name": "sequential-pool",
      "source": "mutants/sequential_pool.go.txt",
      "why": "no concurrency at all"
    }
  ]
}
```

**Modes**

- `go run ./tools/grade` checks every solution and every mutant. CI runs this.
- `-unit 07` or `-unit job-queue` limits it to one unit.
- `-solutions` skips mutants. `-count N` overrides the count.
- `-mine 07` grades the learner's own code. It compiles once with `go test -race -c`, runs each top-level test separately, and prints a checklist of `PASS`, `FAIL` or `TODO`. Today the first `panic("TODO…")` aborts the run and hides every other result.

**Rules**

- Discover units by finding `grade.json`, so Stage 2 can move directories freely.
- Always run with `-race -shuffle=on` and an explicit timeout.
- `old` must match exactly once. Otherwise report a spec error, which catches mutants that have gone stale.
- A mutant that does not compile is a spec error, not a kill.
- A mutant is killed by a test failure or a timeout. Print which test killed it.
- Exit 0 when clean, 1 for a failing solution or a surviving mutant, 2 for a spec error.
- Run at most `min(4, NumCPU/2)` jobs at once so timing tests stay reliable.

**Steps**

1. Write the tool with its own tests, using small fixture units in `testdata/`: a clean unit, a survivor, a stale `old`, and a mutant that does not compile.
2. Convert units to one suite. Delete `solutions/*_test.go` and `capstones/*/solution/*_test.go`, but first merge what only the solution copy has:
   - `TestStopWithoutStart` moves to `kv-store/store_test.go`. `TestSweeperPurgesExpiredKeys` is replaced in WP3.
   - `rate-limiter/solution/bench_test.go` moves up beside the stub.
3. Give each solution file the same package name as its stub (`exercises`, `jobqueue`, and so on), because the overlay requires it. Those directories still build and vet normally.
4. Change the Makefile: `exercise` and `capstone` call `grade -mine`, `test` and `race` call `grade -solutions`, and a new `grade` target runs everything.

**Check:** `go test ./tools/... && go run ./tools/grade -solutions -unit 07`

**Checkpoint:** `tools: add grade, single test suite per unit`

### WP3. Capstone correctness

For each one: add the tests, apply the fix, then add the mutants. The code shown below was run against both the original and the fixed versions.

- **These fail on the original and pass once fixed:** `TestErrorWhileSubmitterBlocked` and `TestEvictionNeverGrantsQuota`.
- **The other tests shown pass on the original too.** They are there to kill the mutants, so prove each one by watching its mutant fail.
- **Tests described only in words have not been written yet.** Watch those fail on the original first.
- Run `gofmt` after pasting.

#### job-queue

**Bug.** `Submit` holds `p.mu.RLock` while blocked on a full queue (`solution/queue.go:88`). A worker recording an error needs `p.mu.Lock` (`:167`). Neither can proceed.

**Fix.** Give errors their own mutex, `errMu sync.Mutex`, and use it in `record` and `Errors`. Never hold it while blocking.

**Also fix**

- `queue.go:34`: the stub's TODO tells learners to use one mutex for the closed flag and the errors, which is the bug. Replace it with "add the state you need".
- `queue_test.go:238`: `TestConcurrentSubmitAndShutdown` only fails if *more* than 400 jobs ran. Count the `nil` returns from `Submit` and require `processed == accepted`.
- `README.md`: explain why the two locks must be separate.

**Tests to add**

```go
// Real time on purpose: synctest cannot detect goroutines blocked on a mutex.
func TestErrorWhileSubmitterBlocked(t *testing.T) {
	p := New(1)
	boom := errors.New("boom")
	started, release := make(chan struct{}), make(chan struct{})
	p.Submit(t.Context(), func(context.Context) error { close(started); <-release; return boom })
	<-started
	p.Submit(t.Context(), func(context.Context) error { return nil }) // fills the queue

	unblocked := make(chan struct{})
	go func() {
		p.Submit(context.Background(), func(context.Context) error { return nil })
		close(unblocked)
	}()
	time.Sleep(50 * time.Millisecond) // let the submitter block
	close(release)
	select {
	case <-unblocked:
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock: Submit still blocked after a worker became free")
	}
}

func TestBlockedSubmitRejectedOnShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := New(1)
		release := make(chan struct{})
		block := func(context.Context) error { <-release; return nil }
		p.Submit(t.Context(), block)
		synctest.Wait()
		p.Submit(t.Context(), block)
		got := make(chan error, 1)
		go func() { got <- p.Submit(context.Background(), block) }()
		synctest.Wait()
		go p.Shutdown(context.Background())
		synctest.Wait()
		if err := <-got; !errors.Is(err, ErrPoolShutdown) {
			t.Errorf("blocked Submit = %v; want ErrPoolShutdown", err)
		}
		close(release)
	})
}

func TestShutdownDeadlineCancelsJobs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := New(1)
		saw, quit := make(chan struct{}), make(chan struct{})
		defer close(quit)
		p.Submit(t.Context(), func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				close(saw)
			case <-quit:
			}
			return nil
		})
		synctest.Wait()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		p.Shutdown(ctx)
		synctest.Wait()
		select {
		case <-saw:
		default:
			t.Error("job context was never cancelled")
		}
	})
}

func TestErrorsReturnsCopy(t *testing.T) {
	p := New(1)
	boom := errors.New("boom")
	p.Submit(t.Context(), func(context.Context) error { return boom })
	p.Shutdown(t.Context())
	p.Errors()[0] = nil
	if p.Errors()[0] == nil {
		t.Error("Errors exposes the internal slice")
	}
}
```

**Mutants**

- `shared-mutex`: record errors under `p.mu` again.
- `lost-jobs`: return `nil` instead of `ErrPoolShutdown` from the `closing` case.
- `no-cancel`: drop `p.jobCancel()` in the deadline branch of `Shutdown`.
- `exposed-slice`: return `p.errs` directly.
- `panic-kills-worker`: remove the `recover`.

#### rate-limiter

**Bug.** Evicting an idle key throws away its spent quota. With a limit of 5 per minute and 5ms idle eviction, one client got 50 requests through in about 60ms.

**Fix.** Eviction must never create quota.

- Token bucket: evict only if the key is idle *and* its bucket would have refilled: `b.tokens + elapsed*rate >= burst`.
- Sliding window: use `max(maxIdle, 2*window)` as the idle threshold.

**Also fix**

- Rewrite the three eviction tests named under "Traps", using `synctest` and waiting long enough for quota to be fully restored.
- Convert the remaining sleep-based tests to `synctest`. No injectable clock is needed, because `time.Now` is virtual inside the bubble.
- Document the invariant in `README.md`.

**Tests to add**

```go
func admitted(allow func() bool) (n int) {
	for n < 1000 && allow() {
		n++
	}
	return n
}

func TestIdleDoesNotExceedBurst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tb := NewTokenBucket(5, time.Minute)
		tb.Allow("k")
		time.Sleep(time.Hour)
		if got := admitted(func() bool { return tb.Allow("k") }); got != 5 {
			t.Errorf("admitted %d after a long idle; want the burst of 5", got)
		}
	})
}

func TestWindowBoundary(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sw := NewSlidingWindow(10, time.Minute)
		admitted(func() bool { return sw.Allow("k") })
		time.Sleep(time.Minute + time.Millisecond)
		if got := admitted(func() bool { return sw.Allow("k") }); got > 1 {
			t.Errorf("admitted %d just after rollover; want at most 1", got)
		}
	})
}

type blockingEvictor struct{ entered, release chan struct{} }

func (b blockingEvictor) EvictIdle(time.Duration) int {
	b.entered <- struct{}{}
	<-b.release
	return 0
}

func TestSweeperStopWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ev := blockingEvictor{make(chan struct{}), make(chan struct{})}
		sw := NewSweeper(ev, time.Second, time.Second)
		<-ev.entered
		stopped := make(chan struct{})
		go func() { sw.Stop(); close(stopped) }()
		synctest.Wait()
		select {
		case <-stopped:
			t.Error("Stop returned while a sweep was still running")
		default:
		}
		close(ev.release)
		<-stopped
	})
}

func TestEvictionNeverGrantsQuota(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, l := range []interface {
			Limiter
			IdleEvictor
		}{NewTokenBucket(5, time.Minute), NewSlidingWindow(5, time.Minute)} {
			total := 0
			for range 10 {
				total += admitted(func() bool { return l.Allow("k") })
				time.Sleep(6 * time.Millisecond)
				l.EvictIdle(5 * time.Millisecond)
			}
			if total != 5 {
				t.Errorf("%T admitted %d; want 5", l, total)
			}
		}
	})
}

func TestEvictsOnceHarmless(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tb, sw := NewTokenBucket(5, time.Minute), NewSlidingWindow(5, time.Minute)
		tb.Allow("k")
		sw.Allow("k")
		time.Sleep(3 * time.Minute)
		if tb.EvictIdle(time.Second) != 1 || sw.EvictIdle(time.Second) != 1 {
			t.Error("keys with fully restored quota must be evicted")
		}
	})
}
```

**Mutants:** `no-burst-cap`, `fixed-window` (estimate is just `c.curr`), `stop-does-not-wait`, `evict-grants-quota`.

#### kv-store

**Bugs**

- Refreshing one key's TTL a million times left a million heap entries and 69 MiB of heap.
- `Snapshot` holds the write lock while writing. A slow writer blocked `Get` for 882ms.
- The learner's suite never checks the sweeper, and the solution's sweeper test passes with no sweeper because `Get` and `Len` expire lazily.

**Fixes**

- Rebuild the heap when stale entries outnumber live ones, called from every write that can create a stale entry (`Set`, `SetWithTTL`, `Delete`, `Restore`). The trial version kept the heap at 1 entry over a million refreshes, in 135ms.

  ```go
  func (s *Store) compactLocked() {
  	if len(s.expiries) < 64 || len(s.expiries) <= 2*len(s.items) {
  		return
  	}
  	live := s.expiries[:0]
  	for _, e := range s.expiries {
  		if s.items[e.key] == e {
  			live = append(live, e)
  		}
  	}
  	clear(s.expiries[len(live):])
  	s.expiries = live
  	heap.Init(&s.expiries)
  }
  ```

- In `Snapshot`, copy the records under the lock, release it, then encode.
- Add `Resident() int` to the API, stub included. It counts entries in memory, expired or not, and makes the sweeper observable.

**Tests to add**

```go
func TestSweeperFreesMemory(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewStore()
		s.StartSweeper(time.Second)
		defer s.Stop()
		s.SetWithTTL("k", "v", time.Second)
		time.Sleep(5 * time.Second)
		synctest.Wait()
		if n := s.Resident(); n != 0 {
			t.Errorf("%d expired entries still resident", n)
		}
	})
}

func TestExpiryNeverDeletesFreshValue(t *testing.T) {
	for i := range 4000 {
		s := NewStore()
		s.SetWithTTL("k", "old", -1) // already expired
		var wg sync.WaitGroup
		start := make(chan struct{})
		for range 4 {
			wg.Go(func() { <-start; s.Get("k") })
		}
		wg.Go(func() { <-start; s.Set("k", "new") })
		close(start)
		wg.Wait()
		if v, ok := s.Get("k"); !ok || v != "new" {
			t.Fatalf("iteration %d: fresh value lost", i)
		}
	}
}
```

- `TestRefreshIsBounded`: a million `SetWithTTL` calls on one key grow `HeapAlloc` by less than 8 MiB after `runtime.GC()`.
- `TestSnapshotDoesNotBlockReaders`: with a writer blocked on a channel, `Get` returns within 2 seconds of real time.

**Mutants:** `noop-sweeper`, `expiry-race` (delete without checking `cur == e`), `snapshot-under-lock`, `no-compaction`, `restore-resets-ttl`.

#### mini-redis

**Bugs**

- One client sending 200 MiB with no newline grew the server's heap to 197 MiB.
- There are no read or write deadlines.
- `TestGracefulShutdown` is flaky under `-race`. It reads `ConnectionsActive` before the handlers have finished.

**Fixes**

- Cap lines at 64 KiB with `bufio.NewReaderSize` and `ReadSlice`. On `bufio.ErrBufferFull`, reply `-ERR line too long` and close.
- Set an idle read deadline and a write deadline per command.
- In the test, wait for `ListenAndServe` to return, then check the counter.
- State in `README.md` that there is no connection cap and that shutdown closes connections without draining pipelined commands. Stage 3 addresses both.

**Test to add**

```go
func TestReturnMeansDrained(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	s := NewServer()
	done := make(chan error, 1)
	go func() { done <- s.ListenAndServe(ctx, "127.0.0.1:0") }()
	addr := waitAddr(t, s.Addr)
	for range 200 {
		c, err := net.Dial("tcp", addr.String())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		io.WriteString(c, "PING\n")
		bufio.NewReader(c).ReadString('\n')
	}
	cancel()
	<-done
	if n := s.Stats().ConnectionsActive; n != 0 {
		t.Errorf("ListenAndServe returned with %d handlers running", n)
	}
}
```

- `TestOversizedLineRejected`: send 1 MiB with no newline and expect an error reply or a close.
- `FuzzExecute`: no input panics, and every reply ends in `\r\n`.

**Mutants:** `no-drain` (remove `s.wg.Wait()`), `unbounded-line`, `del-counts-missing`.

**Check for WP3**

```sh
go run ./tools/grade -unit job-queue
go run ./tools/grade -unit rate-limiter
go run ./tools/grade -unit kv-store
go run ./tools/grade -unit mini-redis
```

**Checkpoint:** one commit per capstone.

### WP4. Exercise suites that reject wrong answers

Keep each change small, because Stage 2 replaces most of these. The goal is that a pass means something. Every "accepts today" item becomes a mutant.

- **01**
  - Accepts today: quadratic `+=` concatenation.
  - Add: an allocation bound (at most 15 allocations for 1,000 parts), plus empty and invalid UTF-8 inputs.
- **02**
  - Accepts today: `return []int{0, 0, 99}`.
  - Add: compare the whole result with `append(slices.Clone(src[start:end]), v)`, several ranges, and a source with spare capacity.
  - State what `InvertMap` does with duplicate values.
- **03**
  - Accepts today: an error returned without calling `fn`; `return 20`.
  - Add: the non-panicking path calls `fn` and returns nil. `panic(io.EOF)` is matched by `errors.Is`. `panic(nil)` yields `*runtime.PanicNilError`.
  - Contract change: wrap error panic values with `%w`. The solution needs this too.
- **04**
  - Accepts today: `IsInterfaceDataNil` still panicking.
  - The shipped solution is also wrong. `solutions/p04_interfaces.go:18` returns `s == nil`, which is false for the typed nil the function exists to detect.
  - Add: true for `(*Dog)(nil)`, false for `&Dog{}`, and true for a nil interface. Document the last one.
- **05**
  - Works as it is. Delete `heapSink`.
- **06**
  - Accepts today: a sequential sum.
  - Replace `SumWithGoroutines` with `ParallelSum(nums []int, workers int, f func(int) int) int`, checked for elapsed virtual time and peak concurrency under `synctest`.
  - Add closed-channel and nil-channel cases for `NonBlockingReceive`.
- **07**
  - Accepts today: an unlocked counter in most runs, and a pool with no workers.
  - `-race` now comes from the tool. Add the pool test shown below, and define what `numWorkers < 1` does.
- **08**
  - Accepts today: `time.Sleep(latency)` followed by `ctx.Err()`.
  - Add: the exact virtual-time test shown below, an error when no user is present, and proof that a plain-string key does not collide.
  - Delete `TestFetchDataWithTimeout_ContextErrAfterTimeout`. It only tests the standard library.
- **09**
  - Accepts today: `Error()` still panicking (`fmt` hides the panic) and unwrapped errors.
  - Add: the exact `Error()` text, `err != ErrNotFound` together with `errors.Is`, and extraction with `errors.AsType`.
- **10**
  - Accepts today: a `Deduplicate` that overwrites the caller's slice.
  - Add: the input is unchanged. A popped element can be collected, checked with `weak.Make` after `runtime.GC()`. The shipped `Pop` fails this because it never clears the slot, so fix it.
- **11**
  - Accepts today: `return 1, 1`.
  - Replace with `WithProcs(n int, f func())`, which sets `GOMAXPROCS`, runs `f`, and restores the old value even if `f` panics.
- **12**
  - Accepts today: a setter that does nothing and a constant heap size.
  - Add: setting 200 then 50 returns 200, and `GetHeapStats` rises by at least 60 MiB while 64 MiB is retained.
- **13**
  - Accepts today: `[]byte(s)` and a constant tag.
  - Add: `unsafe.SliceData(b) == unsafe.StringData(s)` on a run-time string, two different fields, a pointer argument and a missing field.
- **14**
  - Accepts today: `prefix + ": " + msg`, which is also faster than the pooled solution (about 45ns against 57ns, one allocation each).
  - Replace with `WriteLog(w io.Writer, prefix, msg string) error`, which must not allocate in steady state and must keep concurrent writers' lines intact. The trial version measured 0 allocations.
- **15**
  - Already rejects wrong answers. Rename the "unicode palindrome" case, which uses `level`, and add a real one such as `été`.

**Tests for 07 and 08.** They were run against a correct version, which passed, and a sequential, uncancellable one, which failed.

```go
func TestFetchStopsAtDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
		defer cancel()
		start := time.Now()
		FetchDataWithTimeout(ctx, time.Hour)
		if got := time.Since(start); got != 10*time.Millisecond {
			t.Errorf("returned after %v; want exactly 10ms", got)
		}
	})
}

func TestPoolIsConcurrentAndBounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var running, peak atomic.Int64
		start := time.Now()
		WorkerPool(3, []int{1, 2, 3, 4, 5, 6}, func(x int) int {
			n := running.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(time.Second)
			running.Add(-1)
			return x * 2
		})
		if got := time.Since(start); got != 2*time.Second {
			t.Errorf("6 one-second jobs on 3 workers took %v; want 2s", got)
		}
		if peak.Load() != 3 {
			t.Errorf("peak concurrency %d; want 3", peak.Load())
		}
	})
}
```

**Check:** `go run ./tools/grade` reports no survivors and at least 2 mutants per module.

**Checkpoint:** `exercises: suites reject known-wrong implementations`

### WP5. Labs

1. **11, `lab/schedtrace/main.go:29`.** It never exits. `time.After` delivers one value, so one goroutine stops and the rest spin. Close a channel instead: `time.AfterFunc(4*time.Second, func() { close(stop) })`.
2. **05, `lab/README.md`.**
   - Split the verdict into "compiler says" and "allocates at run time". Scenario 3 (`fmt.Println(42)`) makes 0 allocations. Scenario 6 makes 1 with `n=16` and 0 with `n=4`, because the stack limit for variable-size `make` is 32 bytes.
   - Fix the build path at line 14. It fails when followed literally.
   - Add a small test that asserts those allocation counts.
3. **12, `lab/README.md`.** Build first, then run the binary. `go run` mixes the toolchain's own `gctrace` lines into the output (171 lines against 160).
4. **11 and 14.** Put a prediction question before each expected result, and hide results in a `<details>` block as module 05 does.
5. Add `make labs`, which builds every lab and runs the self-terminating ones under a timeout.

**Check:** `make labs`

**Checkpoint:** `labs: fix termination and wrong answers`

### WP6. Correct the claims

Where a claim can be tested, add a test in `internal/claims/claims_test.go` named after the claim. Items marked **[test]** were already confirmed that way.

**Wrong**

- `02/easy.md:12`: `unsafe.Len` does not exist. Remove it.
- `02/medium.md:14`: `slices.Concat` arrived in Go 1.22, not 1.21, and is not relevant here. Remove it.
- `02/medium.md:20`: maps never shrink their storage. Drop "only happens via rehash".
- `02/medium.md:32`: concurrent map detection is best effort. It does not catch every case and does not mean the table was corrupted.
- `02/hard.md:25`: old-style evacuation happened on writes and deletes, not reads.
- `02/real-interview-q-a.md:18-19`: `[]*T` *raises* GC cost. It measured about 2× slower than `[]T` for 2 million elements. Rewrite the advice and the follow-up.
- `03/README.md:27`: Go 1.13 brought defers to about 35ns. The ~1ns figure belongs to open-coded defers in 1.14.
- `03/hard.md:6`: defers in loops use heap records (`runtime.deferproc`), not stack ones. **[test: inspect `-gcflags=-S` output]**
- `03/real-interview-q-a.md:6`: by default only the panicking goroutine's stack is printed. `GOTRACEBACK=all` prints the rest.
- `04/hard.md:18` and `04/real-interview-q-a.md:22`: boxing does not depend on being larger than a word. Any value that is not pointer-shaped is boxed, apart from special cases such as constants and small integers. **[test]**
- `04/hard.md:30`: there is no trailing padding in `Bad`. The 3 bytes come before `d`.
- `04/hard.md:44`: `int` and `uint` do not share generated code. **[test: `go tool nm` shows separate `go.shape.int` and `go.shape.uint` bodies]**
- `04/real-interview-q-a.md:16`: embedding a struct also promotes methods and satisfies interfaces, as `easy.md` correctly says.
- `05/medium.md:24`: variable-size stack `make` arrived in Go 1.25, not 1.20.
- `05/hard.md:24`: its limit is 32 bytes, not 128 KiB. **[test]** The 128 KiB limit is for declared variables, and implicit ones have a 64 KiB limit.
- `06/easy.md:27`: buffered channels also give a happens-before edge from a send to its receive.
- `07/README.md:33`: Go's `Cond.Wait` has no spurious wakeups. The loop is needed because the condition can change before the waiter runs.
- `07/medium.md:34`: `OnceFunc`, `OnceValue` and `OnceValues` re-panic on every call and never retry. **[test]**
- `07/real-interview-q-a.md:46`: `time.AfterFunc` has existed since Go 1. `context.AfterFunc` is the 1.21 addition, and either way it is one timer per job.
- `08/real-interview-q-a.md:6`: Go uses timer heaps, not a timer wheel.
- `10/README.md:37-38`: `int` and `float64` do not share a code body. Types share one when their underlying types match, and all pointer types share one. **[test]**
- `10/easy.md:27`: `any`-constrained values cannot be compared with `==` at all. It is a compile error.
- `10/real-interview-q-a.md:18`: reword "share one stencil". `Cache[string, …]` and `Cache[*Key, …]` do not share.
- `11/easy.md:12`: goroutines do not start at 8 KB.
- `11/hard.md:12`: on overflow the *first* half of the local queue moves to the global queue.
- `11/medium.md:12`: `sysmon` retakes a P after at least 20µs, not about 10µs.
- `11/real-interview-q-a.md:12`: remove the unedited self-correction and the "dedicated P arrangement", which does not exist.
- `12/README.md:47`: `GOMEMLIMIT` is a soft limit and cannot guarantee preventing OOM kills.
- `12/medium.md:8`: mark termination has not re-scanned stacks since Go 1.8.
- `12/hard.md:20`: the hard limit is `(1 + GOGC/100) × goal`, not about 1.1×.
- `13/hard.md:16`: the pointer arithmetic starts from `&s.b`, so it points at the next field. It must start from `&s`, or better, use `unsafe.Add`. **[test]**
- `13/hard.md:25`: `cgocheck=1` is always the default, not only for tests and race builds.
- `13/hard.md:28`: C may keep a Go pointer if it is pinned with `runtime.Pinner`. Add it.
- `13/hard.md:37`: `ValueOf(x)` is unsettable because `flagAddr` is missing. `flagRO` marks unexported fields.
- `13/hard.md:43`: `-d=checkptr=2` forces heap allocation. It does not add checks.
- `14/README.md:14`: the block profile covers all channel operations, not only unbuffered ones.
- `14/medium.md:55`: `time.Sleep` does not appear in the block profile. **[test]**

**Out of date**

- `01/medium.md:17`: `bytes.Buffer.String()` still copies. "Historically" is wrong.
- `04/README.md:23` and `real-interview-q/google.md:54`: runtime structures are Go, not C.
- `05/hard.md:6`, `06/README.md:12`, `06/easy.md:21`, `06/hard.md:22` and `11/README.md`: 2 KB is the minimum. Since Go 1.19 the starting size adapts to the average stack in use.
- `06/hard.md:34` and `06/real-interview-q-a.md:34`: `time.Tick` no longer leaks, as of Go 1.23.
- `10/README.md:88`, `10/hard.md:12` and `10/real-interview-q-a.md:12`: Go 1.27 added generic methods. Interface methods still cannot declare type parameters. **[test]**
- `12/README.md:46`, `12/easy.md:22` and `12/hard.md:20`: since Go 1.18 the target is `live + (live + GC roots) × GOGC/100`.
- `13/README.md:28` and `13/real-interview-q-a.md:12`: a cgo call measured 40–50ns here, and Go 1.26 cut the overhead by about 30%.
- `13/hard.md:32`: `GODEBUG=cgocheck=2` was replaced by a `GOEXPERIMENT` build.
- `14/README.md:103` and `14/hard.md:25`: PGO devirtualization began in 1.21. The 1.22 notes report 2–14%.
- `14/README.md:118`: recommend `b.Loop()` and keep `b.N` as history.
- `14/hard.md:19`: 1.21 cut tracing overhead, and the tracer was overhauled in 1.22.
- `14/hard.md:31`: Linux uses per-thread timers (`timer_create`), not only `setitimer`.

Label each corrected runtime statement as **spec**, **documented** or **implementation (Go version)**.

**Check**

```sh
go test ./internal/claims/
grep -rn 'unsafe.Len\|spurious and missed\|8 KB today' core-topics   # no output
```

**Checkpoint:** `docs: correct technical claims, add executable checks`

### WP7. Interview files

Do not fix these solutions. Stage 2 turns them into debugging exercises and will take the originals from git history. Add this banner above each one, naming the broken property but not the cause:

> **Known defect.** This solution does not satisfy: *(property)*. Finding out why is an exercise.

- `stripe.md` Q1: one charge per idempotency key under concurrent requests.
- `coinbase.md` Q1: price priority.
- `uber.md` Q3: workers stop on context cancellation, and `Submit` is safe after `Stop`.
- `doordash.md` Q1: only a limited number of probes in half-open, and old failures do not accumulate forever.
- `cockroachdb.md` Q1: sort order for negative timestamps, and no heap allocation.
- `kubernetes-cncf.md` Q1: exponential backoff, and no goroutines left after shutdown.
- `cloudflare.md` Q3: does not block fast producers.

Also:

1. Delete the "80/20 Priority & Frequency Matrix" in `real-interview-q/README.md` (line 49 onwards). Its percentages have no source.
2. Change "complete working solutions" at line 3 of the same file.
3. Remove false statements about the capstones:
   - `system-design/distributed-rate-limiter.md:86`: "injectable clock".
   - `system-design/job-scheduler.md:80` and `system-design/README.md:25`: "retries".
   - `system-design/lru-cache-service.md:84`: "benchmarks proving the memory ceiling".

**Checkpoint:** `interview: label defective solutions, remove unsupported claims`

### WP8. Tooling, CI and README

1. **`tools/mdcheck`**
   - Run each complete program with `-race` and a 10-second timeout, not just compile it. All 23 current programs pass this.
   - Fail on read errors, which are swallowed today, and fail if no program was found.
   - Skip `plan/`.
   - Report skipped fragments per file. There are 106 today.
2. **`tools/ankiexport`**
   - Put a code block that follows a question on the *front* of the card. Two cards strand it on the back: `08/medium.md:23` and `09/medium.md:13`.
   - Escape HTML and convert code fences.
3. **Makefile:** `make ci` runs exactly what CI runs: `fmt vet lint build grade claims mdcheck labs`.
4. **CI:** call `make ci`. Add `govulncheck` and a nightly job running `grade -solutions -count 100`. Set a job timeout of 15 minutes or less so a deadlock fails fast.
5. **README.md:** remove "portfolio-grade", "race-clean", "leak-free" and "20-topic". Say plainly that the repo is being rebuilt, and link to `plan/`.
6. **Delete:** `syllabus.txt`, `practice-go/`, `REVIEW.md` and the generated `anki.tsv`. Git history keeps the tracked ones. Move anything still useful from `REVIEW.md` into `plan/` first.

**Checkpoint:** `ci: one gate locally and in CI; remove stale docs`

---

## Exit gate

All of these must pass from a clean checkout:

```sh
make ci                                          # everything CI runs
go run ./tools/grade                             # 0 survivors, 0 spec errors
go run ./tools/grade -solutions -count 100       # no flakes, no hangs
go test ./internal/claims/
```

Also confirm by hand:

- [x] Every WP6 item is corrected, or listed below with a reason.
- [x] `job-queue` at `4793a54` fails `TestErrorWhileSubmitterBlocked`, and the new version passes.
- [ ] No file in the repo claims something the gate does not show. *Partly:* the claims named in this plan are gone, and `README.md` says what is unchecked. Statements in the notes without a label were not reviewed.
- [ ] CI passes on the branch, once you have asked for a push. *Not pushed yet, so the workflow has never run on GitHub.*

## If the session runs short

Stop at any checkpoint. The order is by value: WP1–WP3 remove the dangerous parts, and WP4 makes practice meaningful. WP5–WP8 can go to a follow-up session using the same kickoff prompt plus "continue from WP*n*".

---

## Handoff out (fill in at the end)

Stage 2 reads this section first.

- **Finished on / final commit:** 2026-12-24, branch `stage-1-trust`. The last code change is `e73d367`; this section was filled in after it.
- **Exit gate output,** from a clean clone with go1.27.2 on linux/amd64:

  ```
  make ci                                     exit 0, 1m29s
    grade: 19 units, 0 failing solutions, 84 mutants, 84 killed, 0 survivors, 0 spec errors
    ok   golang-interview/internal/claims     (20 tests)
    mdcheck: 23 programs run, 0 failed, 106 fragments skipped
  make soak  (grade -solutions -count 100)    exit 0, 4m29s
    grade: 19 units, 0 failing solutions
  ```

- **Grade totals:** units 19, mutants 84, survivors 0. At least 2 mutants per unit. The full mutant run was repeated twice more with the same result. The soak and the two repeats ran on `223d890`; the only code change since then removes one redundant line from `tools/grade`.
- **Changes from this plan, and why:**
  - *Lint suppressions* use `//nolint:staticcheck // reason`. golangci-lint ignores `//lint:ignore`. Two findings (SA4006) were not intentional code but a side effect of stubs that panic, so `.golangci.yml` excludes SA4006, SA4008 and SA4017 in stub tests, and nothing else.
  - *`make ci` needs `make tools` once.* The linter is pinned in the Makefile and installed in `.bin/`. A `tool` directive would have added several hundred indirect dependencies to `go.mod`.
  - *`make ci` also runs `tooltest`,* the tests of `tools/`. The list in WP8 left them out.
  - *CI* uses Go 1.27.x and not `stable`, because `internal/claims/` describes 1.27. `govulncheck` is a job of its own.
  - *mini-redis* has exported `IdleTimeout` and `WriteTimeout` fields. The suite must also compile against the stub, so without them no test could reach the deadlines. For the same reason `FuzzExecute` talks to a running server.
  - *kv-store:* the snapshot test also calls `Set`, because holding only the read lock would still block readers once a writer waits. `TestTTLExpiry` checks `Len` before `Get`, which purges the key.
  - *job-queue:* `TestConcurrentSubmitAndShutdown` submits until it is rejected. With 50 jobs each, the submitters were usually done before the shutdown began.
  - *WP4:* tests that passed on an untouched stub were removed or rewritten. All 104 tests now report `TODO` there. Doc comments in the stubs state what the new tests require.
  - *More mutants than listed,* where a new test had none to prove it.
  - *Lab 12* said that GC CPU doubles with `GOGC=50`, next to a table that showed otherwise. *Lab 14* said that `burnCPU` leads the flat profile. It does not; the SHA-256 block function does. Both are corrected.
  - *`plan/notes-from-review.md`* lists topics in the old notes that neither Stage 2 nor Stage 3 covers.
  - *`anki.tsv`* was never tracked, so no commit can delete it. The copy in the main checkout is still there.
- **WP6 items not corrected, and why:** none. Two figures differ from this plan because they were measured again:
  - `[]*T` against `[]T`: marking took 3.5 to 6 times as much CPU for 32-byte elements with pointers, and 1.1 to 1.2 times for 256-byte ones, not "about 2×".
  - An empty cgo call took 34 to 35 ns here, so the text says 35–50 ns.
  - These have no test and were checked against the Go 1.27.2 source or the release notes: adaptive stack size, `sysmon`'s 20 µs, the overflow of the local run queue, mark termination, the hard heap limit, profiling timers, `cgocheck`, `Cond.Wait`, map race detection, and everything about versions before 1.27.
- **`grade.json` format as built, if it differs from WP2:** the same. `count` defaults to 1 and `timeout` to 30s. `timeout` applies to `count` runs; with a larger `-count`, the tool starts a new process every `count` runs, so a hang is reported after one timeout. Unknown fields are an error. The tool also has `-root`, and reports every test that kills a mutant.
- **New traps worth knowing:**
  - **`sync.Pool` drops a quarter of what it is given under `-race`.** An allocation test on pooled code needs room for that. `AllocsPerRun` rounds down, which helps if a miss costs few allocations.
  - **Inlining hides allocations.** `AllocsPerRun` on a function that can be inlined, with a constant argument or an unused result, may report 0. Call it through a package-level variable.
  - **`/gc/scan/heap:bytes` does not measure GC cost.** It counts an object only up to its last pointer, so `[]*T` can have fewer scannable bytes than `[]T` and still cost more.
  - **`go run` always exits with 1** when the program fails. Build `tools/grade` to see its exit codes 1 and 2.
  - **A mutant may survive because another call hides it.** Run a new test against its mutant before trusting it. One of the mutants written here survived the first time.
- **Open questions for the owner:**
  - `make vuln` fails with the installed go1.27.2 because of four advisories in the standard library. All are fixed in go1.27.5, where the check passes. Upgrade, or add `toolchain go1.27.5` to `go.mod`?
  - Should the topics in `notes-from-review.md` get units, or stay recall-only?
  - `grade.json` sits beside the stubs and gives away hints. Is that acceptable for learners? Stage 2's hidden mutants for `4-engineering/testing` will need an answer.

What Stage 2 can rely on once the gate passes:

- `tools/grade` finds units by `grade.json`, so directories can move.
- Go 1.27 and `testing/synctest` are available everywhere.
- `internal/claims/` exists and runs in CI.
- The buggy originals are still at commit `4793a54` for use in `debug/`.
