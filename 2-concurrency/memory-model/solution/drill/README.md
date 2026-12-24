# Answers: the litmus programs

| Program | Answer | Why |
|---|---|---|
| P01 | racy | Nothing orders the assignment to `config` before the reads. A reader might see the pointer and an empty `Name`, or never see the pointer at all. `time.Sleep` orders nothing. |
| P02 | go statement | Everything before the `go` statement is ordered before the start of the new goroutine. |
| P03 | racy | The first `if !ready` reads without the lock, while another goroutine writes under it. A goroutine may see `ready` as true and `config.Name` still empty. This is the classic *double-checked locking*. |
| P04 | racy | `stop` is written and read without synchronisation. The compiler may even read it only once and turn the loop into an endless one. |
| P05 | channel capacity | The k-th receive from a channel with capacity C is ordered before the completion of the (k+C)-th send. With capacity 1, each `<-sem` comes before the next `sem <-`. |
| P06 | racy | The end of a goroutine is not ordered before anything. That it "must have" finished is a statement about time and not about order. |
| P07 | waitgroup | Each goroutine writes a different element, so they do not conflict with each other. `Done`, which `Go` calls, is ordered before the return of `Wait`, and so before the read. |
| P08 | atomic | The `Load` that sees `true` observes the `Store`, and is therefore ordered after it. `data` was written before the `Store`. |
| P09 | racy | `hits++` is a read and a write. No race is benign: the language gives the program no meaning that you could rely on, and "about right" is not a guarantee either. |
| P10 | unbuffered receive | A receive from an **unbuffered** channel is ordered before the completion of the corresponding send. The write comes before the receive, and the read after the send. |
| P11 | racy | With a buffer, the send completes without waiting for the receive. The rule for P10 no longer holds. The rule for capacity would order this receive only before the *second* send. |
| P12 | channel close | Closing a channel is ordered before every receive that returns because the channel is closed. |
| P13 | racy | A read lock lets several goroutines in. An increment is a write, whether the key exists or not. |
| P14 | once | The return of the function in `once.Do` is ordered before the return of every call of `Do`, also of those that did not run it. |

P03 and P14 have the same purpose. The difference is what the fast path does: `Once` reads its flag atomically, and `P03` does not.
