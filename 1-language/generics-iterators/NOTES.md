# Generics and iterators

A type parameter lets you write a function once and use it with many types, and the compiler still checks everything. An iterator lets you write a loop once and use it with many sources. Both are for people who write libraries more than for people who use them. In application code, you will call generic functions every day and write one now and then.

## Constraints

A constraint says what the body of the function may do with a type.

- `any`: store it, pass it on, return it. No `==`, no `<`, no `+`.
- `comparable`: also `==`, and use it as the key of a map.
- `cmp.Ordered`: also `<` and `>`. Remember that `NaN` is not ordered.
- `interface{ ~int | ~float64 }`: every operation that all listed types have. The **tilde** includes types that are *based on* `int`, such as `type UserID int`. **[spec]** Without it, your own types are left out, and nobody wants that.
- An ordinary interface with methods: call these methods.

Interface types satisfy `comparable` since Go 1.20, although a comparison of two interfaces can panic at run time, if they hold slices, for example. **[spec]**

If a function needs an order that is not `<`, let the caller bring one: `func(a, b K) int`, as in `slices.SortFunc`. It is more flexible than a constraint and works for every type.

## Interface or type parameter?

- **Different behaviour behind one name:** an interface. `io.Writer` does not care what is behind it, and two different things can be in the same slice.
- **The same code for different types, and the type matters outside:** a type parameter. Containers, `Map`, `Filter`, channels of any type.
- `func F[T io.Reader](r T)` is nearly always `func F(r io.Reader)`.
- If the bodies for two types would differ, it is not a case for generics.

Write it for one type first. When the third copy appears, it is time.

## A generic package for others

An exported generic function has more to get right than one of your own, because its constraint is a part of the API. Look at `slices` and `maps`, which show all of these rules:

- **Ask for as little as possible.** `slices.Index` needs `comparable`, `slices.IndexFunc` needs nothing. For each function with a constraint, offer one that takes a function instead: `Sort` and `SortFunc`. Otherwise, everybody whose type has no `<` is locked out.
- **Give back the type that came in.** `func Clone[E any](s []E) []E` turns an `IDs` into a `[]ID`, and its methods are gone. `func Clone[S ~[]E, E any](s S) S` keeps it.
- **Type parameters that cannot be inferred come first,** so that a caller can name them and leave out the rest: `Convert[float64](xs)`.
- **No constraint in the API that lists types,** if a method would do. Nobody outside can add a type to `int | float64`.
- **Think about the zero value.** `func (c *Cache[K, V]) Get(k K) V` cannot say "not there". Return `(V, bool)`.
- **Adding a type parameter breaks clients** that wrote the others down, and so does a stricter constraint. A weaker one is safe for callers. What was *not* generic breaks nearly nobody when it becomes generic, except where the function is used as a value.

**When not to:** if there is only one type today. If the documentation has to explain the constraint in more than one sentence. If an interface would do, because its users can read it. If a type has more than two or three parameters, because each type that contains it needs them too. A little copying is cheaper than an abstraction that nobody understands, and you can still make it generic later. The other way round is a new major version.

## What the compiler does

Types with the same underlying type share one compiled version of a function, and all pointer types share one. The differences come from a hidden table. **[implementation, Go 1.27]** So generic code is not automatically as fast as code written by hand: a method call through a type parameter that is a pointer goes through that table, and often cannot be inlined. For numbers and strings, there is no difference. Measure if it matters.

## Methods

The methods of a generic type use its type parameters. Since Go 1.27, a method of a *concrete* type can have additional ones of its own: **[spec]**

```go
func (m *Map[K, V]) MapValues[W any](f func(K, V) W) *Map[K, W]
```

An interface cannot have such a method, and a generic method does not help to satisfy an interface. Whoever calls a method through an interface does not know the concrete type at compile time. The compiler would have to prepare the method for every possible `W`.

## Iterators

An iterator is a function that calls another function for each value: **[spec]**

```go
type Seq[V any] func(yield func(V) bool)

for v := range seq { body }   // the body becomes yield
```

`yield` returns false when the loop has ended, by `break`, `return` or `goto`. Then the iterator **must** stop and return. If it calls `yield` again, the program panics. **[documented]**

What this gives you:

- **Cleaning up is easy.** The iterator is a normal function call around the whole loop. A `defer` in it runs when the loop ends, whatever the reason is, also for a panic in the body.
- No goroutine, no channel, and usually no allocation, because the compiler inlines simple ones.
- Values can be made one at a time, and only as many as are needed.

Agreements that everybody follows:

- A method that iterates over everything is called `All`. `Values`, `Keys` and `Backward` are common too.
- Say in the comment whether an iterator can be used twice.
- For errors, `iter.Seq2[T, error]`, or a separate method `Err` at the end, as in `bufio.Scanner`.

## Pull

A loop can follow only one iterator. If you need two at a time, for merging or comparing, turn one inside out:

```go
next, stop := iter.Pull(seq)
defer stop()
v, ok := next()
```

`next` lets the iterator run until its next `yield` and then holds it there. Without `stop`, it is held for ever: its deferred functions never run, and its memory is not freed. So `defer stop()` belongs directly after `Pull`. **[documented]** Calling it more than once does no harm.

`Pull` costs a switch between two coroutines for each value. Use it where you need it, and `range` otherwise.

## What you may rely on

**Guaranteed:**

- The body of a generic function is checked against its constraint, not against the types with which you call it. If it compiles once, it compiles for all of them.
- After `yield` has returned false, the loop is over.

**True today, but not promised:**

- Which instantiations share code, and what gets inlined.

## Read next

- [Range Over Function Types](https://go.dev/blog/range-functions), and the documentation of [`iter`](https://pkg.go.dev/iter)
- [When To Use Generics](https://go.dev/blog/when-generics) and [All your comparable types](https://go.dev/blog/comparable)
