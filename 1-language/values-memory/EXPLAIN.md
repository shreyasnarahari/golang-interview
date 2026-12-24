# Explain: values and memory

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. `a := make([]int, 3, 4); b := append(a, 1); c := append(a, 2)`. What is `b[3]`? What is it if `a` is `make([]int, 3)`? Why do the two cases differ?
2. A function gets a slice, appends to it, and returns nothing. When does the caller see a change, and which one?
3. A service reads files of 50 MB and keeps the first line of each. After a hundred files, it uses 5 GB. Explain, and repair it with one call.
4. `for _, r := range s { out += string(r) }`. For which strings is `out` different from `s`? Name two problems.
5. A stack is implemented as `s = s[:len(s)-1]`. What is wrong if the elements are pointers to large objects?
