# An order book: answers

The code is in [`book.go`](book.go).

**What they look at:** the rules, before the data structure. Price first, then time. The price of the trade is that of the order that waited. An order that was filled in part does not go to the back. Then two heaps and a map, with the position in the heap stored in the order, so that `Cancel` does not have to search.

**The usual mistakes:** a `float64` for money. The time as `time.Now()`, which can be the same twice, and does not order anything then. Cancelled orders are only marked, and most orders are cancelled.

## The three questions

1. There are none, and that is on purpose. The result depends on the order of the events, so somebody has to fix it, and one goroutine per share does that. It gets orders through a channel, and writes the events to a log. Several shares are independent, so they can run at the same time.
2. Look at the profile. Usually it is the pointers: `container/heap` with interfaces, and one allocation per order. Real books have an array of price levels around the current price, each with a list of orders in the order of their arrival. The best price is then found in one step, and cancelling only touches a list.
3. Write each accepted order to a log before it is executed. The matching is deterministic, so the same orders in the same sequence lead to the same trades. That needs discipline: no map iteration, no clock, no random number in the matching. Snapshots keep the start short. This is M3 of the [store](../../../../5-systems/store/README.md).
