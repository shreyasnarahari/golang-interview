# Testing: tests that can say no

A test is worth something only if it fails for a wrong implementation. Coverage does not tell you that. It says which lines ran, not whether anybody looked at the result. The question to ask about every test is: *which mistake would this catch?* In this repository, `tools/grade` asks it for you, by running your tests against broken versions of the code.

## Why tests pass when they should not

- **Nothing is compared.** The table is empty, the loop never runs, the error is checked and the value is not.
- **The check cannot fail.** `got != got`, or an expected value that is computed with the function under test.
- **The failure is on another goroutine.** `t.Fatal` ends the goroutine that calls it. **[documented]** It must be called from the one that runs the test. Elsewhere, use `t.Error` and return.
- **The mistake needs a coincidence.** A lost update shows only if two goroutines interleave. A test that starts one goroutine proves nothing about it.

Write the test first and watch it fail, or break the code on purpose for a moment. Both take less time than trusting a test that you have never seen fail.

## Structure

**Table tests** keep the cases next to each other, so a missing case is easy to notice. Give each a name and run it with `t.Run`. Then `-run 'TestX/name'` selects one, and one failure does not stop the others.

**`t.Cleanup`** runs a function when the test and all of its subtests have finished. **[documented]** `defer` runs when the test function returns, and that is *before* its parallel subtests run. Use `t.Cleanup` for anything that subtests share.

**`t.Context`** returns a context that is cancelled just before the cleanup functions run. **[documented]** Start background work with it, and wait for that work in a cleanup function.

**`t.Parallel`** pauses the test until the sequential ones are done, then runs it together with the other parallel ones. It is a statement that the test shares nothing. If that is wrong, the suite becomes flaky.

**`TestMain(m)`** replaces the program's main function for one package. It is meant for things that belong to the whole process: flags, an external program, a check at the end that no goroutine is left. It is the wrong place for state that tests share, because it hides the sharing. When it returns, the process exits with the result of `m.Run`. **[documented, since Go 1.15]**

**`Example` functions** are compiled, and run if they end with an `// Output:` comment. They appear in the documentation, so this is the only documentation that cannot go out of date.

**`httptest`** has two levels. `NewRecorder` calls a handler directly and is fast. `NewServer` listens on a real port, which you need for timeouts, connection reuse and cancellation. The `http-service` unit uses both.

## Time

A test that sleeps is slow and wrong at the same time: `time.Sleep` promises to wait *at least* that long. A longer sleep makes the failure rarer. It does not remove it.

`testing/synctest` runs a function in a **bubble** with its own clock. The clock moves only when every goroutine in the bubble is *durably blocked*, and then it jumps to the next timer. An hour costs nothing, and you can check the state one nanosecond before a deadline and at the deadline.

- Durably blocked means blocked on something that only the bubble itself can end: channels created in the bubble, `time.Sleep`, `WaitGroup.Wait`, `Cond.Wait`. **[documented]**
- A goroutine that waits for a mutex, a system call or the network is **not** durably blocked, and the clock stops. Use `net.Pipe` instead of a real connection.
- When the bubble's function returns, its clock stops for good. **[documented]** Any goroutine that is still blocked then, or only asleep, fails the test. That is a free leak check.
- `synctest.Wait` returns when all other goroutines in the bubble are durably blocked. It also orders their earlier writes before your next reads.
- Time passing does **not** order memory. If you read a variable, sleep, and a timer then writes it, the race detector reports the pair. Use an atomic counter.

## Concurrency

`-race` finds two accesses to the same memory that are not ordered, if both happen in this run. It has no false positives. It says nothing about code that did not run, about a deadlock, or about a race *condition* in which every access is locked, such as reading a balance and writing it back in two critical sections. **[documented]**

So aim for overlap: start several goroutines, let them use the same key, and call every pair of methods. Then check an invariant that a lost update breaks, such as a sum.

## Fuzzing

A table contains the cases that you thought of. A fuzz target states a property, and the fuzzer looks for an input that breaks it. Good properties do not repeat the implementation:

- **Round trip:** `Decode(Encode(x))` is `x`.
- **No panic** on arbitrary input, for anything that parses.
- **Agreement** with a slow, obvious version.

Plain `go test` runs the target once for each seed: the `f.Add` calls and the files below `testdata/fuzz/`. **[documented]** The fuzzer writes a failing input there. Commit it, and it becomes a regression test.

## Flaky tests

The causes are nearly always shared state, real time or order dependence. `-shuffle=on` changes the order and prints the seed, so that a failure can be repeated. `-count=100` and a busy machine reveal the rest. A retry is not a repair: it teaches everybody to ignore the suite, and some of those failures are bugs in the product.

## Coverage

`go test -coverprofile=c.out` followed by `go tool cover -html=c.out` shows what never ran. Use it to find forgotten branches. Do not use it as a goal: a suite without a single comparison can reach 100%.

## Benchmarks

Write `for b.Loop() { … }`. It leaves the setup before the loop out of the measurement, and it keeps the compiler from removing the calls in the loop whose results are unused. **[documented, since Go 1.24]** One number is not a result. The `profiling` unit shows how to compare two versions.

## What you may rely on

**Guaranteed:**

- The race detector reports only real races, and only among the code that ran.
- In a bubble, time moves only when every goroutine is durably blocked.
- Seeds of a fuzz target run on every `go test`.

**True today, but not promised:**

- The order of the tests, and which parallel tests overlap.
- How long `time.Sleep` takes beyond its argument.

## Read next

- [`testing`](https://pkg.go.dev/testing) and [`testing/synctest`](https://pkg.go.dev/testing/synctest)
- [Data Race Detector](https://go.dev/doc/articles/race_detector)
- [Go Fuzzing](https://go.dev/doc/security/fuzz/)
