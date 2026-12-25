# Reading the past: answers

The code is in [`versions.go`](versions.go).

**What they look at:** that a snapshot is only a *number*, and that a version is visible from its own number until the next version. Everything else follows. And cleaning up, which most candidates forget until they are asked.

**The usual mistakes:** a deletion removes the key, and an old snapshot loses the value. Cleaning keeps only what the *oldest* snapshot needs and everything newer, so one forgotten report keeps all versions. That is what many databases really do, because it is cheaper.

## The three questions

1. Remember for each snapshot which versions became old while it was the last one to see them, and look only at those. Or clean in the background, in portions, as databases do (VACUUM in PostgreSQL, compaction in LSM trees). Then `Versions` is only right after a while, and the contract has to say so.
2. A metric for the age of the oldest open snapshot, and an alarm. `runtime.AddCleanup` on the Snapshot can close it when nobody has it any more, as a safety net. A limit for the age ends it by force, and its reads return an error ("snapshot too old", as Oracle says).
3. The later one overwrites the earlier, or both keep a rule that is broken only together (write skew: two doctors both go off duty). Against the first, check at the commit whether a key that you write has a newer version than your snapshot. Against the second, check the keys that you have *read* as well.
