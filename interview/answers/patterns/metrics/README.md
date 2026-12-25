# A registry for counters: answers

The code is in [`metrics.go`](metrics.go).

**What they look at:** that finding a counter and increasing it are two things. Finding needs a lock and a string. So a caller looks it up once, at the start, and keeps the pointer. Increasing is one atomic instruction.

**The usual mistakes:** the key of the map is `name + label + value`, so `ab`+`c` and `a`+`bc` are the same. One lock for everything, held while a snapshot is written to a slow network. No limit for the labels: a user ID in a label is the most common way to kill a monitoring system.

## The three questions

1. The memory of the counter moves from core to core, and each one waits for it. Divide it into parts, each in a cache line of its own, and add them up when reading. Go has no cheap way to ask for the current P, so take a random part, or one that belongs to the worker. Reading gets slower, and nobody minds.
2. With a histogram: counters for "up to 10 ms", "up to 25 ms" and so on. The limits are fixed in advance, and percentiles are estimated from them. Histograms of several instances can be added up. Percentiles that were calculated in each instance cannot, and the mean of a p99 means nothing.
3. Each counter by itself is right. Between two counters, there can be increases: errors may be higher than requests for a moment, although each error is a request. For monitoring, that does not matter, as long as nobody divides one by the other and expects at most 1. A consistent picture would need a lock for all, on the path of every request.
