# A work queue without duplicates: answers

The code is in [`reconcile.go`](reconcile.go).

**What they look at:** that the queue holds *keys* and not events. The function looks at the current state itself, so it does not matter how many changes there were. That makes it robust: a lost or doubled event does no harm.

**The usual mistakes:** a key that is added during its run is dropped as a duplicate, although the run may have read the old state already. Or it is queued at once, and a second worker takes it. A `time.Sleep` for the backoff blocks a worker. The timer of the pause and an `Add` both lead to a run.

## The three questions

1. It takes a worker for the length of a run, once per pause, and with the longest pause that is little. Harm comes from many such keys, or from runs that hang: each run needs a timeout. And somebody has to see it: a metric for keys with a long pause.
2. Not if the start adds all keys, as Kubernetes controllers do. The queue is only a list of hints, and the truth is elsewhere. In addition, all keys are added again every few minutes, in case an event was lost.
3. Two runs for the same key at once are possible again, in different processes. Either one is the leader and the other waits, with a lease that has to be renewed. Or the keys are divided. Whatever you choose, the writes need a condition (a version that must not have changed), because a leader can lose its lease without noticing.
