# Explain: methods and interfaces

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. `Counter does not implement Incer (method Inc has pointer receiver)`. A colleague changes the receiver to a value, and it compiles. What have they done?
2. When is an `error` that prints as `<nil>` not equal to `nil`?
3. `io.Reader` allows `n > 0` together with `err != nil`. Which mistake does this lead to, and in which situations do users notice?
4. A struct embeds `*sql.DB` "to save typing". Name two consequences for its users.
5. Two embedded types both have a method `String`. Does the program compile? What does `fmt.Println` print for the outer type?
