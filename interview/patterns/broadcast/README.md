# A chat room with slow readers

**Time: 30 minutes**, with the tests.

Thousands of clients watch the same stream of messages. One of them is on a train. The others must not notice.

The contract is in [`broadcast.go`](broadcast.go).

```bash
make try U=patterns/broadcast
```

## Then they ask

1. 100,000 subscribers in one room, 100 messages per second. Where does it hurt?
2. A client comes back after 10 seconds. How does it get what it has missed?
3. Why a mutex, and not one goroutine that owns the map, as in many examples?

[Answers](../../answers/patterns/broadcast/README.md)
