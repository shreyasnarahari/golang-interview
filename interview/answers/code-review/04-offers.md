# Offers: the key

**12 points** altogether. A good review finds 7 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | All goroutines append to `offers` without a lock | A data race. Offers get lost. | A mutex, or an element of its own for each shop |
| 3 | When the time is up, `Find` sorts and returns `offers`, while goroutines still write to it | A data race with the caller, who has long gone on with the slice | Copy under the lock, or collect through a channel, and stop collecting |
| 2 | One shop with an error makes the whole result an error | The caller usually throws the offers away when `err != nil`. The comment says that a shop that does not answer is left out. | Return an error only if no shop has answered, or an error per shop |
| 2 | `<=` in the comparison of `sort.Slice` | The order is not valid if two prices are equal, and the result is then not defined | `<`, or `slices.SortFunc` with `cmp.Compare` |
| 1 | At the same price, the order is random | Tests that fail now and then, and pages that jump | Compare the names as well |
| 1 | Nothing limits the number of requests at once | With 5,000 shops, there are 5,000 connections | A semaphore |

**No defect:** The goroutine with `wg.Wait` ends as soon as all shops have returned, and they get the context. It lives longer than `Find`, but not for ever. The loop variable is a new one in each round since Go 1.22.

The second defect is easy to miss after the first one has been found. A lock around `append` alone does not repair it.
