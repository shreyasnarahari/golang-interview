# 🧪 Lab: Escape Analysis Scavenger Hunt

`escapehunt/` contains one program with 10 short functions, each a distinct
stack-vs-heap scenario. Your job: **predict first, verify second.**

## How to run

From the repository root:

```bash
go build -o /dev/null -gcflags='-m' ./core-topics/05-pointers-memory-allocation-escape-analysis/lab/escapehunt
```

Or from this directory (`lab/`):

```bash
go build -o /dev/null -gcflags='-m' ./escapehunt
```

Use `-gcflags='-m -m'` for the escape *flow*, which says why the compiler
decided as it did.

That is half of the story. The compiler reports where a value *may* have to
live. How often the program really allocates is a separate question, and only a
measurement answers it:

```bash
go test -v ./escapehunt      # from this directory
```

## Worksheet

For each function in `escapehunt/main.go`, write down two predictions **before**
scrolling to the answers: what `-m` says about the marked variable, and how many
heap allocations one call makes.

| #  | Function         | Variable        | `-m` says | Allocations |
|----|------------------|-----------------|-----------|-------------|
| 1  | `sum`            | `total`         |           |             |
| 2  | `newCounter`     | `count`         |           |             |
| 3  | `report`         | `value`         |           |             |
| 4  | `fixedWindow`    | `make([]int, 8)`|           |             |
| 5  | `dynamicWindow`  | `make([]int, n)`|           |             |
| 6  | `localWindow`    | `make([]int, n)`|           | `n=4`: , `n=16`: |
| 7  | `bigBuffer`      | `buf` (1 MiB)   |           |             |
| 8  | `counter`        | `n`             |           |             |
| 9  | `leak`           | `x`             |           |             |
| 10 | `send`           | `v`             |           |             |

## Answer key

<details>
<summary>Reveal answers (go1.27.2, linux/amd64)</summary>

`TestAnswerKey` checks the "Allocations" column. It is per call, for a call that
is not inlined.

| #  | Compiler says (`-m`)               | Allocations | Why |
|----|------------------------------------|-------------|-----|
| 1  | nothing: it stays on the stack     | 0 | Returned by copy; the value never outlives the frame. |
| 2  | `moved to heap: count`             | 1 | A pointer to `count` is returned, so it outlives the frame. |
| 3  | `42 escapes to heap`               | **0** | `fmt.Println` takes interfaces, so 42 is boxed. But it is a constant, and the box is read-only data in the binary. |
| 4  | `make([]int, 8) does not escape`   | 0 | Constant, small size; the backing array fits the frame. |
| 5  | `make([]int, n) escapes to heap`   | 1 | The slice is returned, so its backing array outlives the frame. |
| 6  | `make([]int, n) does not escape`   | **0 for `n=4`, 1 for `n=16`** | See the note below. |
| 7  | `moved to heap: buf`               | 1 | A declared variable over 128 KiB never goes on the stack. |
| 8  | `moved to heap: n`, `func literal escapes to heap` | 2 | One for `n`, which is captured by reference, and one for the closure that is returned. |
| 9  | `moved to heap: x`                 | 1 | Stored in a package-level variable, reachable after return. |
| 10 | `moved to heap: v`                 | 3 | One for `v`: escape analysis does not follow values through a channel, not even a local one. Two for the channel and its buffer of pointers. |

**Scenario 3:** "escapes to heap" does not mean "allocates". Change `value` to
something the compiler cannot know, such as `os.Getpid()`, and measure again.

**Scenario 6:** "does not escape" does not mean "never allocates" either. The
compiler does not know `n`, so it cannot reserve a big enough frame. It reserves
32 bytes and checks the size at run time. Four `int`s fit; five do not, and the
slice comes from `runtime.makeslice` on the heap. This is the implementation
since Go 1.25. Before that, a `make` with a variable size always allocated.

</details>

## Reading tips

- Ignore the lines pointing into `main` (high line numbers): passing every
  result to `fmt.Println` boxes them, so `~r0 escapes to heap` there is the
  interface-boxing rule again, not a property of the scenario.
- Look for `can inline` lines: when a call is inlined, the callee's locals are
  analyzed in the caller's frame, which can change escape outcomes. Add a
  `//go:noinline` directive to any scenario and re-run to compare.
- Re-run with `-gcflags='-m -m'` on a scenario you got wrong — the
  `flow:` trace shows the exact assignment chain that forced the escape.
