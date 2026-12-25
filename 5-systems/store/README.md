# The store: one system, five milestones

Here you combine what the units have taught one at a time. You build a key-value store that must not lose data, you prove that it does not, you make it fast, and you defend the design.

| | You write | Command |
|---|---|---|
| **M1** [`m1-core/`](m1-core/store.go) | an ordered map in memory, with deadlines and snapshots | `make try U=store/m1` |

**What to read:** [`SPEC.md`](SPEC.md) has the promises and what will be done to break them. The comment at the top of each stub has the same promises next to the interface. Neither says how to do it, because finding that out is the exercise.

**What to write besides code:** [`DESIGN.md`](DESIGN.md), your log of decisions. Fill it in while you decide, and not afterwards. The [defence](DEFENCE.md) at the end asks about it.

**Your own code carries over.** `m2-server` runs on your `m1-core`, and so on. If you are stuck, or want to skip a milestone, copy its reference and go on from there:

```bash
cp 5-systems/store/solution/m1-core/*.go 5-systems/store/m1-core/
```

Otherwise stay out of `solution/` and of `grading/`. One exception is not yours to avoid: the tests of M3 use the fake file system from `solution/m4-failure/`, which is what you will write yourself in M4. Do not read it before.

You may split your code over as many files as you like. The tests use only what the stubs declare.
