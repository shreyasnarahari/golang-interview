# Debug: the HTTP service

This unit has no broken program of its own. Two from the collection belong here:

- [`debug/02`](../../../debug/02-double-charge/): a client that repeats its request is charged twice.
- [`debug/09`](../../../debug/09-one-client/): a single client needs all of the memory.

```bash
make debug U=debug/02
make debug U=debug/09
```

Afterwards, look at your own service. Which of its requirements prevents the same mistake there, and which test would show it?
