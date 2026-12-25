# Reviewing a design

For the reviewer, a person or an assistant. Half an hour of reading, half an hour of writing.

**The attitude:** you are looking for what will hurt in production, not for what you would have done yourself. A finding names a *situation* and its consequence: "If the worker is suspended for longer than its lease, then two of them write the same file." It is not "Have you thought about leases?"

## Go through it

**Invariants**

- [ ] For each invariant: try to construct a sequence of events that breaks it. Write down the best attempt, also if it fails.
- [ ] Is one missing? Read the failure table, and ask after each row: what does the user believe now that is not true?
- [ ] Do two of them contradict each other in some case?

**Failures**

- [ ] What if the other side is slow instead of dead? If it answers *after* we gave up?
- [ ] What if the process ends between any two steps? Go through the most important sequence line by line.
- [ ] What is repeated, and what happens if the first attempt did succeed?
- [ ] What fills up when nobody looks: queues, files, memory, connections?

**Concurrency**

- [ ] Does every goroutine have an owner who waits for it?
- [ ] Who may write each piece of shared data?
- [ ] What happens during the shutdown, and what if it takes too long?

**Limits and numbers**

- [ ] Is there a limit for everything that somebody else controls?
- [ ] Take the largest numbers from the requirements and calculate: memory, bytes per second, syncs per second. Do they fit?

**Alternatives and tests**

- [ ] Would a simpler design satisfy the same invariants?
- [ ] Is there a claim that no test in the plan would notice if it were false?

## Write it up

For each finding: where, the situation, the consequence, and how bad it is.

- **Must change:** an invariant can be broken.
- **Should change:** it works, and it will hurt.
- **Question:** the document does not say.

End with a verdict: go ahead, go ahead after the changes, or think again. And one sentence about the best idea in the document, because the author should keep that one.

## Prompt for an assistant

> Review the design document `DESIGN.md` with `5-systems/independent/REVIEW-CHECKLIST.md`. You are an experienced engineer who will be on call for this system. Do not rewrite the design and do not suggest code. For every invariant, try to construct a concrete sequence of events that breaks it, and show me the attempt even if it fails. Sort the findings into "must change", "should change" and "question". Where you are not sure, say so. End with a verdict.
