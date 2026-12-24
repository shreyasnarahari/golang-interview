# Values and memory: who shares what?

Assignment, passing an argument and returning a result all do the same in Go: they **copy the value**. **[spec]** There are no references. What confuses people is that some values are small descriptions of memory that is somewhere else. The description is copied, and the memory is then shared.

| Type | What is copied | What is shared |
|---|---|---|
| number, `bool`, array, struct | everything | nothing |
| pointer | the address | what it points to |
| string | address and length | the bytes, which nobody can change |
| slice | address, length and capacity | the elements |
| map, channel, function | one pointer | everything |

A struct is copied with all of its fields, so a struct with a slice in it shares the elements of that slice.

## Slices

A slice is a window onto an array. `len` is the size of the window, and `cap` goes from its start to the end of the array. Four consequences: **[spec]**

- `b := a[1:3]` copies nothing. A write through `b` is visible in `a`.
- `append` writes into the same array **if the capacity allows it**, and allocates a new one if not. So whether two slices still share memory after an `append` depends on the capacity. That is why you always write `s = append(s, x)`.
- The part of the array beyond `len` belongs to somebody. `append(a[:2], x)` overwrites `a[2]`. A full slice expression, `a[:2:2]`, limits the capacity and prevents that.
- A small slice keeps the *whole* array alive. If you want to keep ten bytes out of ten megabytes, copy them: `bytes.Clone`, `slices.Clone`.

Functions in the package `slices` that remove elements (`Delete`, `Compact`) return a shorter slice of the same array, and set the freed elements to zero since Go 1.22. **[documented]** The original variable must not be used any more.

A nil slice and an empty one behave the same way in `len`, `append` and `range`. They differ in `== nil` and in JSON (`null` against `[]`).

## Strings

A string is a sequence of **bytes** that nobody can change. It usually holds UTF-8, but nothing enforces that.

- `len(s)` and `s[i]` count bytes.
- `for i, r := range s` decodes characters, and `i` is the position of the byte. An invalid byte becomes `U+FFFD` with a width of 1. **[spec]** If you write these runes back, the result differs from the original.
- `utf8.RuneCountInString` counts code points. What a person sees as one character can be several of them.
- A substring shares the memory of the whole. `strings.Clone` makes it independent.
- `+` in a loop copies everything again each time. Use a `strings.Builder`.

## Maps

A map variable is a pointer. A function that gets a map changes the caller's map. In the zero value, `nil`, reading works and writing panics. **[spec]**

- The order of a `range` loop is unspecified, and is different each time on purpose.
- Deleting during a loop is allowed. An entry that is added during the loop may or may not appear. **[spec]**
- `m[k].field = v` does not compile, because elements are not addressable. They move when the map grows.
- `NaN` is a valid key, and you will never find it again, because it is not equal to itself.
- Concurrent use with at least one writer is a race. The runtime notices some of the cases and stops the program.

What a map looks like inside, and why it never shrinks, is in the unit [`allocation`](../../3-runtime/allocation/NOTES.md).

## Zero values and removed values

Every type has a usable zero value or should have one. It is what `var x T` gives you, and it is also the tool to **let go** of something. If a slice is used as a queue or a stack, an element that you have "removed" is still in the array and is kept alive by it. Set the slot to zero before you move the index. `clear(s)` does that for a whole slice.

## The same text a million times

A field like `country string` in ten million records costs 16 bytes each, plus the text if every record brings a copy of its own. The package `unique` (since Go 1.23) keeps one copy of each value and gives you a handle with the size of a pointer. Comparing two handles compares two pointers. **[documented]** Values that nobody has a handle for any more are collected. It pays off for many records with few different values, and costs a lookup in a global table for each new handle.

## When to pass a pointer

- The function has to change the value, or the type must not be copied (a mutex in it, for example): a pointer.
- The value is large, some hundreds of bytes, and a benchmark shows that it matters: a pointer.
- Otherwise a value. It cannot be nil, nobody can change it behind your back, and it can stay on the stack.

## What you may rely on

**Guaranteed:**

- Everything is copied, and you know what the copy contains.
- The bytes of a string never change.
- `append` returns the slice that is valid from now on.

**True today, but not promised:**

- By how much the capacity grows.
- The order in which maps are iterated, not even that it is random.

## Read next

- [Go Slices: usage and internals](https://go.dev/blog/slices-intro) and [Robust generic functions on slices](https://go.dev/blog/generic-slice-functions)
- [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings)
- [New unique package](https://go.dev/blog/unique)
