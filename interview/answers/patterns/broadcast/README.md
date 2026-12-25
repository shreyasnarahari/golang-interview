# A chat room with slow readers: answers

The code is in [`broadcast.go`](broadcast.go).

**What they look at:** what you do with the slow one, and that you *say* it. There are three possibilities: wait (then one stops all), drop messages (then nobody knows what is missing), or end the connection (then the client comes back and asks for what it has missed). For a chat, the third is right. For a price, the second would be: only the latest one counts.

**The usual mistakes:** a send while holding a lock, which can wait. A channel that is closed by the subscriber while the room sends: a panic. One goroutine for each message and subscriber, which loses the order.

## The three questions

1. 10 million sends per second under one lock. Divide the subscribers into groups, each with a goroutine and a lock, and give each group the message once. The next limit is the network: each message is written 100,000 times. Encode it once, and share the bytes.
2. Number the messages, and keep the last ones in a ring. The client says the last number that it has seen. If that is still in the ring, it gets the rest, in the same step as the new subscription, or there is a gap. If not, it has to load the state anew.
3. Both are right. With a goroutine, Publish has to hand over the message, and then waits for this goroutine, or needs a buffer that can be full. And somebody has to end it. As the work under the lock is short and never waits, the mutex is simpler here.
