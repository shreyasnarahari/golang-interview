# Debug: failure

This unit has no broken program of its own. Take [`debug/03`](../../../debug/03-breaker-opens/), the circuit breaker that opens for no reason and does not protect when it should.

```bash
make debug U=debug/03
```

Afterwards, look at your repair again: what state is the breaker in if the probe panics?
