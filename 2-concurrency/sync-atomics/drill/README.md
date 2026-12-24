# Drills: sync and atomics

1. `directory.go` is written already and can deadlock. Repair it.
2. `Lazy` in `drill.go`: a one-time initialisation that tries again after a failure.
3. `Limits` in `drill.go`: a configuration that many goroutines read without waiting.

```bash
make try U=sync-atomics/drill
```

For the first one, write down the order of events that leads to the deadlock before you change anything. It needs two goroutines and one line of the documentation of [`sync.RWMutex`](https://pkg.go.dev/sync#RWMutex).
