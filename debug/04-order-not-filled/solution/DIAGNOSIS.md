# Diagnosis

## Root cause

`Place` looks only at the first order in the list and relies on it being the best one. The comments on `buys` and `sells` say "best price first". But new orders are appended at the end. The lists are in the order of arrival, and nobody ever sorts them. An invariant that exists only in a comment does not hold.

In the example, the first sell order costs 31,000. That is too much for the buyer, so the loop ends, and the order for 30,000 behind it is never looked at.

## Evidence

- `show` needs three orders. If orders 1 and 2 change places, the trade happens. The result depends on the order of arrival, which the contract mentions only for equal prices.
- With at most one waiting order on each side, as in the engineer's test, the list is always sorted.
- There is a second effect that customers do not notice: a sell order may trade with a lower bid although a higher one is waiting.

## Why this fix is enough

There is one place on each side where an order is added, and it now inserts at the right position: behind all orders with a better or equal price. So the list stays sorted by price, and by age among equal prices. Trades only remove from the front, which keeps the order. The loop's assumption is true again, and the loop itself did not have to change.

Sorting with an unstable algorithm after each append would repair the price and break the rule about age.
