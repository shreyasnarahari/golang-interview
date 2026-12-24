# Debug: context

This unit has no broken program of its own. Take [`debug/10`](../../../debug/10-workers-survive/), the worker pool that ignores its cancellation.

```bash
make debug U=debug/10
```

Before you open the code, list the places in which a worker can be blocked, and for each one, what would wake it up when the context ends.
