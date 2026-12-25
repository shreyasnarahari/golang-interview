# Try again, but politely: answers

The code is in [`retry.go`](retry.go).

**What they look at:** why there is a random number. When a service comes back, all clients that failed together come back together, and knock it down again. With "full jitter", they are spread over the whole interval. It looks strange that a pause can be 0, and it is right.

**The usual mistakes:** the pause is `time.Sleep`, and does not end with the context. A pause after the last attempt. Errors are repeated that will never go away, such as 400. `Base << attempt` overflows, becomes negative, and the pauses are gone.

## The three questions

1. Those that do no harm if the first attempt did arrive: reading, setting to a value, deleting. Not "add", "send" or "pay", unless there is an idempotency key. And only if the error can go away: a timeout, 429, 502, 503, a broken connection. Not 400, 401 or 404.
2. The last one gets 3 × 3 × 3 = 27 calls for each request, just when it can least do with them. Try again in one place only, usually the outermost one that knows whether it is worth it. And limit it over all requests: a retry budget, for example at most 10% of all calls may be retries.
3. In virtual time, with `testing/synctest`, so 2,000 runs take no time. The random number is tested by its distribution, with tolerances that are wide enough never to fail by chance: the mean of 2,000 values is off by 10% with a probability that is practically zero. A fixed seed would only test that nothing has changed.
