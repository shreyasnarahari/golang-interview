# Transfer: the key

**15 points** altogether. A good review finds 9 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | The two accounts are locked in the order of the arguments | Two transfers in opposite directions at the same time wait for each other for ever | A fixed order, by ID for example |
| 3 | `amount` can be negative | `Transfer(mine, yours, -100)` takes your money | Refuse everything that is not positive |
| 3 | The balance is checked before the lock is taken | Two transfers at once both see 100, and both take 100 | Check while holding both locks |
| 2 | From an account to itself | It locks the same mutex twice, and hangs for ever | Refuse it, or do nothing |
| 2 | `float64` for money | 0.1 + 0.2 is not 0.3, and after a million bookings, the sum is wrong. `NaN` passes the check of the balance too. | Whole cents, in an `int64` |
| 2 | `History` returns the slice of the account | The caller can change the entries, without the lock | `slices.Clone` |

**No defect:** Holding both locks at the same time is necessary, or somebody sees the money nowhere or twice. `time.Now()` once for both entries is on purpose.

For each pair of locks, ask: who takes them in the other order? For each check: what can happen between it and the action?
