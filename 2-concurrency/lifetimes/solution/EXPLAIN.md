# Answers: lifetimes

1. They block in the send for the rest of the process's life. Nobody receives any more, and a blocked goroutine is never collected, even though nothing can wake it. Their stacks stay in memory, with everything reachable from them: the captured variables, the request, the buffers.
2. Deferred calls run in reverse order. The goroutines wait for the context, so it has to be cancelled before anyone waits for them. In the other order, `Wait` runs first and waits for goroutines that nobody has told to stop.
3. The process ends. `recover` works only on the goroutine that panics, and the server's recover is on the handler's goroutine. The new goroutine has no deferred function that recovers. It needs its own, or it must hand the panic to its owner.
4. It is correct if the buffer has room for everything that can still be sent after the receiver has gone, such as one slot for each of a fixed number of senders. It hides the leak if the number of sends is unknown or larger than the buffer: small inputs in the tests fit, and large ones in production do not.
5. For example: the caller closes a file or a database that the others still use; it reads a result slice while they still write to it, which is a data race; it returns to its own caller with goroutines alive, so that repeated calls exceed the limit that the group was meant to impose.
