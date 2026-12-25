# Debug: designing an API

This unit has no broken program of its own. Take [`debug/11`](../../../debug/11-corrupted-output/), whose output is damaged now and then. The mistake is not in the algorithm but in the contract between two functions: who owns a slice, and for how long?

```bash
make debug U=debug/11
```

Afterwards, change the signature of the function so that the mistake cannot be made any more. What does that cost?
