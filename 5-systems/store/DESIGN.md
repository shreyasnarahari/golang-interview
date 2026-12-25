# Design log

Write an entry when you decide something, before you know how it turns out. When a later milestone proves you wrong, do not change the entry. Add a new one that refers to it.

An entry needs four things. Copy this:

```markdown
### D1. Title (milestone, date)

**Decision:**
**Rejected:** at least one alternative, and why it lost
**Costs:** what gets worse because of this
**Wrong if:** an observation that would change your mind
```

## Questions that need an answer

### M1

- How does a loop over a range see one moment, and what does that cost the writers?
- Who removes expired data, when, and how long can that keep a writer waiting?
- Which work happens under which lock?

### M2

- What is the most memory that one client can take, in bytes? Add it up.
- When exactly is a reply sent? What does that mean for a client that waits, and for one that does not?
- Which commands are executed when a shutdown begins, and which are not? Where is the line?

### M3

- What does each sync policy promise, and to whom? What does a client lose with `SyncEvery`?
- How would committing several writes with one sync change latency and throughput?
- When is it safe to delete an old log file?
- What happens when the disk is full? And when it has space again?
- How do you tell an unfinished record from a damaged one? In which case can you not?
- After a failed sync and a restart, can you trust what you read?

### M4

- Which failures does your fake not have, although a real disk does?
- How do you know that a test which passes has tried anything?

### M5

- Which promise of M1 to M4 makes the store slow? Is it worth it?
- What did you measure that surprised you?

## Entries

