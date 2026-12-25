# A rate limiter per client: answers

The code is in [`limiter.go`](limiter.go).

**What they look at:** the calculation from the time that has passed, instead of a ticker for each client. And whether you see the memory yourself: a map with a million clients that came once.

**The usual mistakes:** tokens are integers, so whoever asks often never gets one, because the parts are cut off. The time is updated when a request is refused, with the same effect. Forgetting a bucket that is *not* full gives a greedy client a new burst. A cache with a fixed size does exactly that.

## The three questions

1. Each machine could get a twentieth of the limit. That is right only if the load is spread evenly. Or the count is in one place, such as Redis with a script, at the price of a round trip per request, and with the question of what happens when that place is down. Or a machine fetches tokens in portions. See the [walkthrough](../../../system-design/distributed-rate-limiter.md).
2. A fixed window allows 200 within two seconds, at the border of two windows. A sliding window needs the time of each request, or an approximation. The bucket has two numbers per client, and its burst is set on purpose.
3. 429 with `Retry-After`, rounded up to seconds, from `wait`. Without it, clients come back at once and make it worse. And they should add a random time, or all of them come back together.
