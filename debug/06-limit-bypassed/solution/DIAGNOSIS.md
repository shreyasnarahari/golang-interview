# Diagnosis

## Root cause

Forgetting a client and giving it a full bucket are the same thing. `Allow` treats an unknown client as a new one, with the full limit. `EvictIdle` deletes a client because it has been *idle*, no matter how much of its quota it has used. If `maxIdle` is shorter than the time that a bucket needs to fill up, a client only has to pause for that long to start afresh.

Each of the two functions is right by itself. The mistake lies in the assumption between them: that an idle client has nothing worth remembering.

## Evidence

- `show` allows 50 requests in about 60 ms, 5 for each burst. That is the full limit for every pause.
- Without the background job, the same client gets 5 requests.
- With pauses shorter than `maxIdle`, it gets 5 as well. So it is the pause that matters.

## Why this fix is enough

A bucket may be forgotten exactly when it is full, because then the client would get the same treatment as a new one. The new condition says that. So eviction no longer changes the answer of any later `Allow`.

The memory is still limited: every bucket is full one interval after its last request, and can go from then on. The number of remembered clients is the number seen in the last interval, or in `maxIdle` if that is longer.

Setting `maxIdle` to at least the interval would also help here. But then the contract depends on two settings that have to agree, in two different places.
