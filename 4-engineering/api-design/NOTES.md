# Designing an API

Code inside a package can be changed at any time. What is exported cannot, once somebody uses it. So an API has two questions that other code does not have: **what do I promise**, and **what can I still change afterwards?**

## Export little

Everything that is exported is a promise: names, types, fields, methods, the text of the documentation, and the behaviour that people have observed. Start with nothing, and export what the first client needs. Adding later is possible. Removing is not.

- **Embedding exports.** A struct with an embedded `sync.Mutex` has the methods `Lock` and `Unlock`, and any client can call them. Give the mutex a name.
- **`internal/` is a border that the compiler guards.** Only code below its parent directory can import it. **[documented]**
- A field that is exported can be set at any time by anybody, without a lock.

## Small interfaces, defined by those who use them

In Go, a type does not say which interfaces it implements. So the *consumer* writes down what it needs, and that is usually one or two methods. An interface next to its only implementation, with all of its methods, helps nobody, and nothing can be added to it later.

**Accept interfaces, return concrete types.** A function that returns a `*File` can get new methods later. If it returns an interface, a new method breaks everybody who has written an implementation. There are two exceptions: `error`, and functions whose purpose is to hide which type it is.

Ask for no more than you need: `io.Writer` and not `*os.File`. But a type parameter that is used once, or an interface with a single implementation, is not flexibility. It is a detour.

## A useful zero value

`var b bytes.Buffer` works, and so does a `sync.Mutex` as a field. The user needs no constructor, cannot forget it, and gets no `nil`. The price is usually one comparison (`if m == nil { m = make(...) }`).

It does not always fit. A type that needs a file or a goroutine needs a constructor. Then let its zero value fail clearly.

## Options

| Form | Good when | Weak point |
|---|---|---|
| a config struct, `Listen(ctx, Config{...})` | the options are data, and the zero value of each means "default" | 0 and "not set" look the same |
| functional options, `New(s, WithRetries(3))` | few users need options, or they come from several packages | each option is one more exported name, and what is possible is hard to find |
| methods, `s.SetLimit(3)` | the object is configured before its first use | nobody enforces "before" |

The standard library mostly uses structs (`http.Server`, `slog.HandlerOptions`, `tls.Config`). Two rules make them last. A new field has to keep the old behaviour when it is zero. And if "none" is a sensible value next to "default", then a caller has to be able to say it: with a negative number, or with a pointer.

## Errors are part of the contract

Say which errors a caller can recognise, and how. There are three steps: a sentinel (`ErrNotFound`, for `errors.Is`), a type (`*PathError`, for `errors.AsType`), or only a text. Export the least that a client needs for its *decision*.

What you wrap with `%w`, you promise. If your function returns a wrapped `sql.ErrNoRows`, clients will look for it, and you can never change the database. Use `%v` for what shall remain yours.

## What nobody can guess

Write it down: whether several goroutines may use a value at the same time, who owns a slice that comes in or goes out, whether `Close` has to be called, and what the zero value means. The usual rule, if nothing is said: functions may be called at the same time, and methods of one value may not. **[documented]** for the standard library.

An **`Example`** is documentation that cannot be out of date. `go test` compiles it, runs it, and compares its output. **[documented]** pkg.go.dev shows it next to the function that is in its name.

## What breaks a client

The compiler finds one half. See the quiz: a method that is added to an interface, a field that is added to a struct whose values are written without field names or used as map keys, a variadic parameter that is added to a function which somebody assigns to a variable.

The [Go 1 compatibility promise](https://go.dev/doc/go1compat) allows itself some of that: new fields and new methods on structs. Do the same, and say so. Then a client that writes `Point{1, 2}` for your struct has been warned, by `go vet` too.

The other half is worse, because it compiles: another order, another default, an error with one more layer around it, a function that now blocks. **With enough users, all observable behaviour will be depended on by somebody**, whatever the documentation says (Hyrum's law).

## How to change something nevertheless

1. **Add, do not change.** `NotifyContext` next to `Notify`, as in `database/sql`: `Query` and `QueryContext`. An additional ability of an argument can be an interface that you look for: `if cs, ok := s.(ContextSender); ok`. `io.Copy` does that with `io.WriterTo`.
2. **Say that the old one is out of date.** A paragraph in its comment that begins with `Deprecated:`. Editors, linters and pkg.go.dev show it. **[documented]** Nothing stops working.
3. **Let the clients be repaired.** With `//go:fix inline` above a function, `go fix` replaces each *call* by the body of the function. It works for constants and type aliases too. **[implementation, Go 1.27]** It is only for a wrapper that does exactly the same as its body. Uses of the function as a value stay.
4. **If it has to break,** the module gets a new major version with a new path, such as `/v2`. Both can be used in the same program. See the unit [`modules`](../modules/NOTES.md).

## What you may rely on

**Guaranteed:**

- A type satisfies an interface through its methods alone. Your interface works with types that are older than it is.
- Packages below `internal/` cannot be imported from outside.
- Within Go 1, programs keep compiling and running, with the listed exceptions.

**True today, but not promised:**

- What exactly `go fix` can inline, and what it leaves alone.
- That `go vet` warns about literals without field names, but only if the struct comes from another package.

## Read next

- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments), on interfaces and on contexts in structs
- [Keeping Your Modules Compatible](https://go.dev/blog/module-compatibility)
- [`//go:fix inline` and the source-level inliner](https://go.dev/blog/inliner)
