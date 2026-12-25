# Charge once: answers

The code is in [`once.go`](once.go).

**What they look at:** the gap between "is there a result?" and "store the result". Two requests that come together both find nothing, and both take the money. So the key has to be *claimed* before the operation begins, in one step with looking.

**The usual mistakes:** the lock is held during the payment, so all customers wait for one bank. A failure is stored, and the customer can never pay. The operation is cancelled together with the client's connection, in the middle of it. The amount is not compared, and a mistake in a client becomes a wrong payment.

## The three questions

1. Here nothing, so the money is taken again. In a real system, the key is claimed in a database, in the same transaction as the business data if possible. After a restart, there is a claim without a result: nobody knows what has happened. Then the bank has to be asked, which works if it gets our key too. Without that, it is a case for a person.
2. Those that are an answer: "card declined" is the same the second time, so it is stored like a success. What is not known, such as a timeout or a 500, must not be stored as final, or the client can never find out. In this interface, op decides: it returns a Response with status 402 and a nil error.
3. Longer than any client repeats its requests, 24 hours for example, and the clients have to know it. With a million payments per day and 200 bytes each, that is 200 MB, so it goes into a database, with an index by time. Do not throw keys away early to save memory: each one is a possible second payment.
