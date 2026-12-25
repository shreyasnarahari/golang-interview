# Debug: modules

This unit has no broken program of its own, because the usual mistakes are not in a program. Take these three reports instead. For each, write down the cause, the command that proves it, and the repair. The answers are in [`../solution/EXPLAIN.md`](../solution/EXPLAIN.md).

1. *"It builds on my machine, and in CI it says `undefined: text.Farewell`. I have checked: the function is there, in the directory next to it."*
2. *"We have a security fix in our `go.mod`: `golang.org/x/net v0.30.0`. The scanner says that the program contains v0.38.0. Is the scanner broken?"*
3. *"Our users cannot install the program: `The go.mod file for the module providing named packages contains one or more replace directives.` But if I clone the repository and run `go install .`, it works."*
