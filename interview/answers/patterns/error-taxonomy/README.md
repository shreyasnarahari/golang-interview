# Errors that a caller can act on: answers

The code is in [`payerr.go`](payerr.go).

**What they look at:** that the kinds follow from what a caller can *do*, and not from where the error was made. Four are enough. And that an unknown error is `Internal`: whoever makes it `Temporary` repeats payments because of a bug.

**The usual mistakes:** the text of the cause reaches the customer. The caller has to compare strings. There is an exported variable for each of 80 codes. An `Is` method that compares all fields, so nobody can ask for the kind alone.

## The three questions

1. The code and the kind, `After`, and an ID with which the full text can be found in our log. Never the chain of causes: the types do not exist on the other side, and the texts are internal. The client library builds an `*Error` from it, so the caller's `errors.Is` works on both sides.
2. Callers with a `switch` that has no default. So document that new kinds can come, and what to do with an unknown one: the same as with Internal. A new Code breaks nobody, if the kind is enough for the decision. That is the reason for two levels.
3. Only with an idempotency key, because nobody knows whether the first attempt has gone through. "May succeed later" and "is safe to repeat" are two questions. See the pattern [idempotency](../../../patterns/idempotency/README.md).
