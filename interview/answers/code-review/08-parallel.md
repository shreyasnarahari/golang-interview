# Parallel map: the key

**14 points** altogether. A good review finds 8 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | The results come in the order in which they are ready | `Map(users, loadName)` gives the names to the wrong users. In a test with quick functions, the order is often right. | `out := make([]B, len(in))`, and each goroutine writes its own element |
| 3 | After an error or the end of `ctx`, all other goroutines are left behind | They block for ever on a channel that nobody reads. In a helper that everybody uses, this ends the process some day. | Wait for all, or channels with room for all |
| 3 | When `ctx` ends, `Map` returns a part of the results *without an error* | The caller believes that this is all | `context.Cause(ctx)` |
| 2 | After the first error, the others go on working | Work for nothing, perhaps for minutes | A context of its own, that is cancelled |
| 2 | One goroutine for each element | With a million elements, a million requests at once | A limit as a parameter |
| 1 | A panic in `f` ends the process, and the caller cannot recover it | It happens in another goroutine | Bring it back to the caller. Or write it into the comment. |

**No defect:** `a` in the loop is a new variable in each round since Go 1.22. An empty `in` returns nil at once, and that is right.

`golang.org/x/sync/errgroup` solves most of this. Whoever says so, and then still names the three defects with 3 points, has understood the question.
