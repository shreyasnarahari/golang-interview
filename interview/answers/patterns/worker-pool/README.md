# A pool that ends properly: answers

The code is in [`pool.go`](pool.go).

**What they look at:** how it ends. A send on a closed channel panics, so somebody has to make sure that no `Submit` is in progress when `jobs` is closed. Here, `closing` wakes them, and the `RWMutex` waits until they have left.

**The usual mistakes:** `close(jobs)` while others send. A check "is it closed?" before the send, with a gap in between. Workers that also watch `closing`, and so leave accepted jobs in the queue.

## The three questions

1. When the queue is full and all workers wait in Submit: nobody is left to make room. With a context that ends, it resolves itself, with an error. Otherwise use two pools, one for each stage, or a queue without a limit, whose memory is then the problem. And a job must never call `Close`, because it would wait for itself.
2. For work that uses the CPU, about GOMAXPROCS. For work that waits, as many as the other side can take: the size of the connection pool, or the limit of the API. Calculate with Little's law: requests per second times seconds per request are in progress at the same time. Then measure.
3. Often not. Goroutines are cheap, and what has to be limited is something else, so a semaphore in front of that is enough. A pool pays off if each worker has something expensive of its own, such as a connection or a large buffer, or if a queue with a limit is wanted.
