# The memory model: which write does this read see?

In a single goroutine, a read sees the last write before it. With two goroutines there is no "before", unless something in the program creates it. The compiler moves instructions, the processor delays writes, and each core has its own view of memory for a while. The memory model says when you may ignore all of that.

The text is short: [go.dev/ref/mem](https://go.dev/ref/mem). Read it once in full. Everything labelled **[spec]** here comes from it.

## Happens before

Two operations are ordered if there is a chain between them. The chain is made of two kinds of link:

- **Sequenced before:** the order of the source, within one goroutine.
- **Synchronized before:** an edge between goroutines, created by a synchronising operation.

If a write *happens before* a read, with no other write in between, the read sees it. **[spec]**

A **data race** is a write to a location that happens concurrently with another read or write of the same location, meaning that no chain orders the two, unless both are operations of `sync/atomic`. **[spec]** A program without data races behaves as if its goroutines were interleaved on a single processor (*DRF-SC*). **[spec]** That is the deal: synchronise, and you never need to think about caches.

## The edges

| Rule | What is ordered before what |
|---|---|
| `go` statement | the statement, before the start of the goroutine |
| channel send | the send, before the completion of the corresponding receive |
| channel close | the close, before a receive that returns because of it |
| unbuffered receive | the receive, before the completion of the corresponding send |
| channel capacity | the k-th receive, before the completion of the (k+C)-th send |
| mutex | each unlock, before every later lock |
| once | the return of `f`, before the return of any `once.Do(f)` |
| waitgroup | `Done`, before the return of the `Wait` that it releases |
| atomic | an operation, before each one that observes its effect |

All of these are **[spec]** or in the documentation of `sync`.

What is *missing* matters just as much:

- **The end of a goroutine is ordered before nothing.** **[spec]** "It must be finished by now" is not an edge. Neither is `time.Sleep`.
- A buffered send does not wait for its receive. So the sender learns nothing from the completion of its send.
- Unlocking one mutex orders nothing for those who lock another one.
- A plain read that happens to see the new value creates no edge. It says nothing about any other variable.

## How to prove that code is safe

1. Pick the two accesses that could conflict. At least one of them is a write.
2. Start at the first one and walk to the next synchronising operation in the same goroutine.
3. Cross to the other goroutine along an edge from the table.
4. Walk down to the second access.

If the walk does not get there, the code has a race, however unlikely it looks. If it does, write the name of the edge into a comment. The next person to change the code needs to know what they must not remove.

## Publishing a value

Most of the time the question is: how does a finished object get from the goroutine that built it to the others? *Build completely, then publish with an edge, then do not change it any more.* A send, a close, an atomic store or an unlock all work. A plain assignment to a shared pointer does not. Readers might see the pointer and not what it points to.

## What a racy program can do

Go limits the damage more than C does. A race does not make the whole program meaningless. Either the implementation reports the race and stops, or each read of a location that is no larger than a machine word sees some value that was really written there. **[spec]**

The limit is the word. An interface, a slice and a string consist of several words, and a race can mix the parts of two values. **[spec]** The type of one with the data pointer of the other, or a long length with a short array: that is memory corruption, in a language without pointer arithmetic. So "it is only a statistic" is no excuse. No race is benign, and the compiler is under no obligation to read a plain variable again in a loop.

## The race detector

`-race` tracks these edges at run time and reports two accesses without a chain. A report is always real. Silence means that *this run* contained no race. It is not a proof. In the other direction, some synchronisation is there by accident: a `fmt.Println` or a lock inside a library can order two goroutines on your machine and not in production. So reason first, and use the detector as a second opinion.

## Atomics

All operations of `sync/atomic` are sequentially consistent: there is one order that everybody agrees on. **[spec]** Go has no relaxed variants. An atomic flag also publishes everything that was written before it. But several atomics do not make one atomic step. `if n.Load() > 0 { n.Add(-1) }` has no data race and is still wrong.

Do not mix atomic and plain accesses to the same variable. The types (`atomic.Int64`, `atomic.Pointer`) rule that out, the older functions (`atomic.AddInt64`) do not.

## What you may rely on

**Guaranteed:**

- The edges in the table.
- Sequential consistency for programs without data races.
- No values out of thin air in a single word.

**True today, but not promised:**

- That a program with a race "works" on amd64. This architecture reorders less than arm64.
- That the map implementation notices concurrent use. The check is best effort.

## Read next

- [The Go Memory Model](https://go.dev/ref/mem)
- [Memory Models](https://research.swtch.com/mm), three articles by Russ Cox
