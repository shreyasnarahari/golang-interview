# Explain: generics and iterators

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. Why does `func Max[T int | float64](a, b T) T` reject `type Celsius float64`, and what is the repair?
2. A colleague writes `func Save[T Storer](s T, data []byte) error`. What do you say in the review?
3. Your iterator reads from a file. How does it make sure that the file is closed after a `break`? What would a version with a goroutine and a channel need for that?
4. `next, stop := iter.Pull(seq)`, and nobody calls `stop`. What stays behind?
5. Why can `MapValues` not be a method of an interface, although the compiler accepts it as a method of `*Map`?
