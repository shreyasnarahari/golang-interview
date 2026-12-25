# A circuit breaker: answers

The code is in [`breaker.go`](breaker.go).

**What they look at:** three states, but above all what happens *between* them. The lock must not be held during the call. So the world can change until the call ends, and its result may belong to a time that is over. A number for the period solves that.

**The usual mistakes:** when the cooldown ends, all waiting requests go through at once and knock the service down again. A probe that is cancelled or panics leaves `probing` set, and the breaker stays open for ever. An old success closes it.

## The three questions

1. In a row is simple, and right if a service works or does not. If one of three replicas is down, there are never many in a row, although a third fails. Then count within a window, and open at 50% of at least 20 calls, for example. The minimum matters: at night, one of one is 100%.
2. One for each thing that can fail by itself: a host, or an endpoint if they have different backends. One for the whole service stops the good ones too. One for each customer never collects enough failures.
3. From the outside to the inside: retry, breaker, timeout, call. So each attempt counts, and a retry sees ErrOpen and gives up instead of trying again. The timeout has to be inside, because the breaker learns about a slow service only through it.
