# Tests for a service

**Time: 30 minutes**

This time the code is there, and it is right. A colleague has written [`reminder.go`](reminder.go), which reminds customers of invoices that are overdue. It uses a database and a mail server, and there is not a single test. You write them, in [`reminder_test.go`](reminder_test.go), without a database, without a mail server, and without waiting for seven days.

The comment above `Run` has six promises. The grader puts nine broken versions in the place of the code, and your tests have to reject at least eight of them.

```bash
make try U=patterns/testable-service
make tests U=patterns/testable-service HINTS=1    # what is wrong with the survivors
```

## Then they ask

1. When do you write a fake by hand, and when do you use a library for mocks?
2. The interfaces `Store` and `Mailer` are in this package, and not next to the database. Why?
3. What do these tests not find, and what would you add before this goes into production?

[Answers](../../answers/patterns/testable-service/README.md)
