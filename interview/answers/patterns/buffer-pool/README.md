# A pool of buffers that does no harm: answers

The code is in [`bufpool.go`](bufpool.go).

**What they look at:** who owns the memory, and until when. `return b.Bytes()` after `Put` is the classic mistake: it works in every test with one goroutine, and in production one customer sees the data of another. The interface here makes it hard to do wrong, because the caller never gets the buffer.

**The usual mistakes:** no limit for the size, so after one export of 100 MB every buffer has 100 MB some day. `Put(b)` with a value instead of a pointer. No `Reset`.

## The three questions

1. If objects are small and cheap: Get, Put and Reset cost more than an allocation. If they are used rarely: the pool is emptied every second garbage collection. And if many are needed at once and then none. Measure with a benchmark and in the profile of the program, or leave it out.
2. Do not copy, but write from the buffer straight to the destination: `func (p *Pool) WriteTo(w io.Writer, write func(*bytes.Buffer) error) error`. The buffer goes back when Write has returned, because an io.Writer must not keep the slice. Then the result never leaves the function.
3. It works, and keeps a fixed number for ever, which can be what you want for large ones. But all goroutines go through one lock. A sync.Pool has a part for each P, so in most cases there is no lock at all, and the garbage collector empties it when nobody needs it.
