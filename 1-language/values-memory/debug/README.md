# Debug: values and memory

This unit has no broken program of its own. Take [`debug/11`](../../../debug/11-corrupted-output/), the parser whose output is corrupted.

```bash
make debug U=debug/11
```

Before you open the code, write down which functions of the standard library return memory that belongs to somebody else, and for how long it is valid.
