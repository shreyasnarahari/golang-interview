# Lab 14: Live Profiling with `net/http/pprof`

Profile a deliberately slow HTTP server and identify its hot functions with `go tool pprof`.

## The Program

`pprofserver/` serves three kinds of endpoints on `:8080`:

- `GET /cpu` — burns CPU hashing in a tight loop (`burnCPU`)
- `GET /alloc` — allocates hundreds of thousands of small buffers (`churnMemory`)
- `/debug/pprof/*` — registered automatically by the blank import `_ "net/http/pprof"`

## Step 1 — Start the server

From this directory (`lab/`):

```bash
go run ./pprofserver
```

## Step 2 — Generate CPU load

In a second terminal, keep the CPU endpoint busy:

```bash
while true; do curl -s localhost:8080/cpu > /dev/null; done
```

## Step 3 — Capture a CPU profile

**Predict.** `burnCPU` is the function with the loop. Which function will be at the
top of `top`, which sorts by *flat* time? Where will `burnCPU` be?

In a third terminal, capture 30 seconds of samples:

```bash
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30
```

Then, inside the interactive pprof shell:

```
(pprof) top
(pprof) top -cum
(pprof) list burnCPU
```

<details>
<summary>What to observe</summary>

`top` is led by the block function inside `crypto/internal/fips140/sha256`, such as `blockAVX2`, with around 80% of the samples. Its exact name depends on your CPU. `main.burnCPU` is far down the list, or missing from it.

*Flat* time is spent in the function itself. *Cumulative* time includes everything it calls. `burnCPU` does almost no work of its own, so it stands out only in `top -cum`, with over 90%. The usual way to find the code *you* can change is to look at cumulative time first.

`list burnCPU` puts nearly all of that time on the line that calls `sha256.Sum256`.

</details>

Add `-http=:8081` to the capture command to browse a flame graph instead.

## Step 4 — Capture a heap profile

**Predict.** `/alloc` keeps its buffers only until the request ends. You capture a heap profile after some requests. Will `churnMemory` show up in `-inuse_space`? In `-alloc_space`?

Stop the CPU load loop, then hammer the allocation endpoint:

```bash
while true; do curl -s localhost:8080/alloc > /dev/null; done
```

And capture:

```bash
go tool pprof -alloc_space http://localhost:8080/debug/pprof/heap
```

Then stop the load, and compare with what is still live after a garbage collection:

```bash
go tool pprof -inuse_space "http://localhost:8080/debug/pprof/heap?gc=1"
```

<details>
<summary>What to observe</summary>

`-alloc_space` counts everything allocated since the program started, freed or not. `main.churnMemory` leads it with about 90%, followed by `fmt.Sprintf`, which it calls.

`-inuse_space` counts what is still live. Once the load has stopped, `churnMemory` is gone from it, because its buffers died with the requests. Look at `-inuse_space` for a leak, and at `-alloc_space` for garbage collection cost.

</details>

## Step 5 (optional) — Execution trace

```bash
curl -o trace.out "http://localhost:8080/debug/pprof/trace?seconds=5"
go tool trace trace.out
```

Stop the server and the load loops when done (`Ctrl-C`).
