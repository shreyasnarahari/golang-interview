# Diagnosis

## Root cause

One mutex protects two things that have nothing to do with each other: the closing of the channel, and the list of errors. `Submit` holds the read lock *while it waits* for room in the queue. Only a worker can make room. A worker whose job has failed needs the write lock in order to record the error, and waits for the submitter to let go. Each waits for the other. The comment in `Submit` considers the shutdown and overlooks the workers.

The deadlock needs a full queue and a failing job at the same time. That is why it shows on bad days.

## Evidence

- `show` stops making progress after a few jobs. The goroutine dump at that point has one goroutine in `Submit`, blocked in `select`, and the workers in `work`, blocked in `sync.(*RWMutex).Lock`. No CPU is used, so this is no endless loop.
- Without failing jobs, all 10,000 go through.
- `-race` is silent. Every access is locked, and that is the problem.

## Why this fix is enough

A deadlock needs a cycle. After the change, a worker takes only `errMu`, and nobody waits for anything while holding it. So a worker always comes back to the queue, and a submitter that holds `mu` is always released. `Shutdown` is the only one that takes `mu` for writing, and it wakes up all submitters first, through `closing`.

The other possible repair is not to hold any lock during the send. Then nothing prevents a send to a closed channel any more, and another mechanism has to keep the promise that every accepted job runs.
