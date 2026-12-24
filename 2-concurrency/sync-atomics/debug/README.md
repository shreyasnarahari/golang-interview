# Debug: sync and atomics

This unit has no broken program of its own. Take [`debug/01`](../../../debug/01-job-queue-stops/), the job queue that sometimes stops. Its cause belongs here.

```bash
make debug U=debug/01
```

Before you open the code, write down what a goroutine dump would look like if two goroutines waited for each other, and what it would look like if one of them waited for a channel instead.
