# Lab: three sick services

There are three small services in [`../services/`](../services/). Each one has one problem, and all of them pass their functional tests. Your task is to find out what is wrong **without reading their code**. In a real system, you know the symptom and have a million lines.

**Record.** Put each service under load, and keep what the runtime can tell you:

```bash
go run ./3-runtime/observability/lab/record a /tmp/a
go tool pprof -top /tmp/a/cpu.pprof
go tool pprof -http=:8080 /tmp/a/mutex.pprof       # the views Graph, Flame Graph and Source
go tool trace /tmp/a/trace.out
```

**Diagnose.** Answer the questions, and measure:

```bash
make predict L=observability
make measure L=observability
```

One of the questions is about a tool that finds nothing, although it sounds like the right one. Say why.

**Fix.** Now open the code. Repair all three services, each with a hidden check:

```bash
make check L=observability
```

The explanations are in [`../solution/LAB.md`](../solution/LAB.md).
