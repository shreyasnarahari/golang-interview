# Quiz: which version, and what is in the program?

Four questions about Minimal Version Selection, and twelve about the rest: retractions, workspaces, vendoring, reproducible builds, and which files take part.

```bash
make predict L=modules     # writes quiz/predictions.json; replace each null
make measure L=modules     # you need 12 of 16
```

All answers come from the `go` command. The program publishes some modules into a directory, uses it as a proxy, and looks. The reasons are in [`../solution/quiz/README.md`](../solution/quiz/README.md).
