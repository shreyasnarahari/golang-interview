# Explain: designing an API

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. Your package exports an interface with five methods, and one type that implements it. What do you change before the first release, and why not later?
2. `New(s Sender)` needs options. Name two ways, and for each a client that it would break, or the reason why it breaks none.
3. Your function returns `fmt.Errorf("load user: %w", sql.ErrNoRows)`. What have you promised?
4. When is `//go:fix inline` wrong, although the new function can do everything that the old one could?
5. A message needs a priority. `Message` is a struct with two fields, and clients use it as a map key and write it without field names. What do you do?
