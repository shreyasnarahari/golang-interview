# Failure: errors, cleaning up, and panics

In Go, an error is a value that a function returns. Nothing happens by itself: whoever gets it has to decide. That is more to write, and it shows every place at which something can go wrong. The work is not in `if err != nil`. It is in these questions: *who needs to know, what do they need to know, and what has to be cleaned up first?*

## Add what the caller does not know

An error travels up through many functions. Each one adds what it knows and nobody else does:

```go
return fmt.Errorf("load config %s: %w", path, err)
```

- No "failed to" or "error while". In a chain, that is only noise.
- Do not repeat what the error says already. `os.Open` has the path in its message.
- **Handle an error once.** Log it *or* return it. Doing both gives you five log entries for one problem.

## Wrapping is a promise

With `%w`, the caller can look inside, with `errors.Is` and `errors.AsType`. With `%v`, there is only the text. The difference is a decision about your **API**: what callers can match, they will rely on. If your package returns `sql.ErrNoRows`, it can never use another database.

- **Within** a package or between closely related ones: wrap.
- **At the border** to others: translate into errors of your own (`ErrNotFound`), and turn the rest into text.
- Let `context.Canceled` and `context.DeadlineExceeded` through. They come from the caller and are meant for the caller.

## Looking inside

- `errors.Is(err, target)`: is this error, or one that it wraps, equal to `target`? For fixed values such as `io.EOF`.
- `errors.AsType[*PathError](err)` (since Go 1.26): the first one of this type. It replaces `errors.As` and its pointer to a variable, which could panic if you got it wrong. **[documented]**
- Both go through the whole tree, also through `errors.Join` and a `fmt.Errorf` with several `%w`. **[documented]**
- Never compare the text of an error. It is for people, and changes.

Some errors are compared with `==` on purpose: `io.EOF` is returned as it is by every `Reader`, and must not be wrapped there.

`errors.Join` combines errors and ignores nil. If all are nil, the result is nil. **[documented]** It is right for things that failed *independently*, such as a write and the `Close` after it.

## defer

- Deferred calls run in reverse order when the function ends, by return, by panic or by `Goexit`. **[spec]**
- The **arguments** are evaluated at the `defer` statement, not at the end. `defer log(time.Since(start))` logs zero. Use a function: `defer func() { log(time.Since(start)) }()`.
- A deferred function can change **named results**. That is how the error of a `Close` gets out.
- In a loop, all of them wait until the end of the *function*. For a thousand files, put the body of the loop into a function.

**The error of `Close` matters when you have written.** The operating system may report only then that the disk is full. After reading, you can ignore it.

## Panics

A panic is for mistakes in the program: an index out of range, a case that cannot happen. Not for a file that is missing, or for wrong input from a user. A library should not panic across its border, except for wrong use by the programmer (`regexp.MustCompile`).

It runs the deferred functions of its goroutine and then ends the **process**. **[spec]** `recover` stops it, under two conditions: it is called *directly* by a deferred function, and on the same goroutine. **[spec]**

Recover only at a border where one unit of work ends: a request, a job, a plugin. There, log the value and `debug.Stack()`, and go on with the next one. After a panic somewhere in the middle, a lock may still be held and a structure half changed. If you cannot say that the state is good, let the process end.

If you only need to **clean up** during a panic, do not recover at all. A `defer` runs anyway, and the panic goes on with its value and its stack. `recover` followed by a new `panic(v)` hides the place where it happened from anybody who reads the crash report with care, and turns two pieces of information into one.

`panic(nil)` becomes a `*runtime.PanicNilError` since Go 1.21, so `recover() == nil` really means "no panic" (or `Goexit`). **[documented]**

## Taking things back

A database can undo a transaction. Calls of three services cannot be undone by anybody but you. The usual way is a list of steps, each with an action that takes it back (a *saga*):

- Undo in reverse order, because later steps can depend on earlier ones.
- One undo that fails must not prevent the others.
- The undo needs a context that has not ended. The cancellation of the request is often the very reason for it.
- Undoing can fail for good. Then a person has to know. Log it separately and loudly.

## What you may rely on

**Guaranteed:**

- Deferred calls run in reverse order in every case, except for `os.Exit` and a fatal error of the runtime.
- `errors.Is` and `AsType` look through every `Unwrap`, in depth, from left to right.

**True today, but not promised:**

- The text of errors in the standard library.
- What a crash report looks like.

## Read next

- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors) and [Errors are values](https://go.dev/blog/errors-are-values)
- [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
