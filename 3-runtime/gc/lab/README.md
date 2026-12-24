# Lab: when does it run, and what does it cost?

**Predict.** You need one formula, and it is in the [notes](../NOTES.md). Work the numbers out before you run anything.

```bash
make predict L=gc
make measure L=gc
```

**Compare.** The next program does the same work with 11 pairs of settings. Before you look at the result, write down which pair will be the fastest, which one will need the least memory, and what will happen with the smallest limit.

```bash
go run ./3-runtime/gc/lab/grid
```

**Fix.** In [`../fix/`](../fix/), a table with millions of entries keeps the collector busy, although it hardly changes. Halve what has to be scanned.

```bash
make check L=gc
```

The explanations are in [`../solution/LAB.md`](../solution/LAB.md).
