# Lab: who allocates?

**Predict.** Thirteen small pieces of code. Write down how many heap allocations each one makes, before you run anything. Several of them contradict what you find in blog posts.

```bash
make predict L=allocation     # writes lab/predictions.json; replace each null
make measure L=allocation
```

For each surprise, find the reason. `go build -gcflags=-m ./3-runtime/allocation/lab/measure` prints what the compiler decided. Two of the answers cannot be seen there. Which ones, and why?

**Fix.** [`../fix/`](../fix/) has a correct program that allocates far too much. Cut its allocations by 90%, with the same output.

```bash
make check L=allocation
```

The explanations are in [`../solution/LAB.md`](../solution/LAB.md).
