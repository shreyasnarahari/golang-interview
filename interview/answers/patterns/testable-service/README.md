# Tests for a service: answers

The tests are in [`reminder_test.go`](reminder_test.go).

**What they look at:** whether your tests fail for the right reasons. One fake, which notes what happens *in order*, answers most questions: was the mail sent before it was noted, does the third one still come after the first has failed? A table is right for the first promise, because there are many cases with the same course. It is wrong for the others.

**The usual mistakes:** the borders are missing (exactly seven days, the third reminder). Errors are compared as text. There is a mock for each call, with the expected arguments, and the test repeats the code line by line: it breaks with every change, and finds nothing. `time.Now` is replaced by a variable of the package, and two tests at the same time change it. In a bubble of `testing/synctest`, the time stands still, and the code needs no change at all.

## The three questions

1. By hand, if the interface has a few methods: ten lines that everybody can read, and that can behave (a map as a database). A library pays off with large interfaces that you do not control, and if the *calls* are the result, for example "exactly one refund". The need for many mocks is usually a sign that the interfaces are too large.
2. The one who uses it knows what it needs: two methods out of the thirty that the database has. So the fake is small, the package does not import the database, and another database fits without a change. The type in the database package does not know this interface, and does not have to.
3. Whether the SQL is right, whether the mail server accepts the address, and what happens if two instances run at the same time: both would send. For the first two, a few tests against the real thing, in a container. For the third, the design has to change: claim the reminder in the database first, with an idempotency key for the mail. And a mail that was sent but not noted is sent again next time. Is that better than one that was noted but never sent? Somebody has to decide that, and the comment above `Run` says how it was decided here.
