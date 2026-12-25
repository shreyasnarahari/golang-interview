# Sessions: the key

**14 points** altogether. A good review finds 8 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | The token is a random number from `math/rand`, with the present second as its seed | Two people who log in within the same second get the *same* token, and one of them is the other. And everybody can calculate the tokens of the last hour: there are 3,600. | `crypto/rand.Text()` |
| 3 | `Get` writes `LastUsed` while it holds only the read lock | A data race between two requests of the same user | A full lock, or an atomic for the time |
| 2 | `Get` returns the pointer to the session in the store | Callers read and change it without the lock. Somebody who appends to `Roles` changes it for all requests. | Return a copy, with a copy of `Roles` |
| 2 | Sessions that have expired are never removed | The memory grows with each login | Remove them in `Get`, and now and then all of them |
| 2 | The passwords exist as plain text, or the interface could not return them | Whoever gets the database has all passwords | Store a slow hash (argon2, bcrypt), and let `Users` compare |
| 1 | "does not exist" and "wrong password" are different answers | One can find out who is a customer | The same text for both, and about the same time |
| 1 | The error of the database becomes "does not exist" | An outage looks like a typing error, in the log too | Tell the cases apart, and wrap the error with `%w` |

**No defect:** `Logout` with an unknown token does nothing, and that is right. The map is made in `New`, so it is never nil.

The worst one takes ten seconds to see, if you ask at once: *where does the token come from?* In code about security, begin with everything that has to be secret.
