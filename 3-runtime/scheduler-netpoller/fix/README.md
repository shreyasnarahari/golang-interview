# Fix: the cheap requests that wait

`Lookup` in [`docs.go`](docs.go) reads one entry of a map. When many documents are being rendered, it still takes a tenth of a second.

```bash
go test -v -run Load ./3-runtime/scheduler-netpoller/fix
```

**The gate,** measured with 4 Ps, on the same machine, in the same run:

- The 99th percentile of `Lookup` is at most a quarter of the original's.
- At least 60% of the original's renderings are done in the same time.
- A `Render` whose context ends before it has begun its work returns at once.

`render` stands for work that you cannot make faster, so leave that function alone.

```bash
make check L=scheduler-netpoller
```
