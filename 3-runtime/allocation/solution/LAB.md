# Answers: who allocates?

All numbers are from Go 1.27 on linux/amd64. They are **implementation**, not promises.

| Question | Answer | Why |
|---|---|---|
| `Fprintln(w, 42)` | 0 | The conversion to `any` needs a pointer to a value. For a constant, the compiler puts the value into read-only data. "Every `fmt` call allocates" is not true. |
| `any = i` | 1 | The value is not known in advance, and the variable may live longer than the function. So it has to be copied to the heap. Values below 256 are an exception: the runtime has a table for them. |
| `make([]int, n)`, 4 | 0 | The size is not a constant, but the slice does not escape. For this case, the compiler reserves 32 bytes on the stack and uses them if the size fits at run time. |
| the same, 16 | 1 | 128 bytes do not fit into these 32. |
| pointer, inlined | 0 | After inlining, the compiler sees that the pointer never leaves the caller. "Returning a pointer allocates" is not true either. |
| pointer, not inlined | 1 | Without inlining, the caller is unknown, and the value has to survive the return. |
| `append` 1000 times | 9 | The capacity doubles at first and grows by about a quarter later. The first few arrays fit into the reserved 32 bytes on the stack, so they do not count. With `make([]int, 0, 1000)`, it is one. |
| `m[string(b)]` | 0 | The compiler knows this pattern and uses the bytes without a copy. It works for a lookup only. `m[string(b)] = v` allocates. |
| closure | 0 | It does not escape, because the function that gets it does not keep it. Neither does the variable that it changes. |
| builder | 1 | `Grow` makes the array, the writes use it, and `String` returns it without a copy. |
| struct, `bool` first | 24 | An `int64` starts at a multiple of 8. So there are 7 bytes of padding after `a`, and 7 after `c`, so that the next element of an array is aligned too. |
| struct, `int64` first | 16 | 8 + 1 + 1, and 6 bytes at the end. |
| map after deleting | 100% | A map never gives its tables back. If it was large once and is small now, copy the rest into a new one. |

`-gcflags=-m` does not show two of them. For `make([]int, n)` it says "does not escape" for both sizes, although one is on the heap. And it knows nothing about how often `append` has to grow. That is why a measurement comes last.

## The fix

The profile shows three sources, in this order:

1. `strings.Split(line, " ")` allocates a slice for each line. `bytes.Cut` returns parts of the line without one.
2. `fmt.Sprintf("%s", …)` copies a string for no reason.
3. `io.ReadAll` and `string(data)` hold the whole file in memory, twice. The outer `Split` adds a slice with one string for each line.

After that, one allocation for each line is left: `sums[string(path)] += n` is an assignment, and needs a real string. With a map of pointers, a known path is only a lookup, and those are free.

There is a trap on the way: `sums[string(path)] = &n` in the rare branch moves `n` to the heap *at its declaration*, for every line. The compiler decides for the variable and not for the branch. `-gcflags=-m` says "moved to heap: n". A copy inside the branch solves it.

What remains depends on the number of different paths, and not on the number of lines.
