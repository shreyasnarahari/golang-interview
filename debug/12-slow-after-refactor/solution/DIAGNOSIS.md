# Diagnosis

## Root cause

`escape` builds a `strings.Replacer` for every string. Building one is expensive: it makes a table for all 256 possible bytes. The result is used once and thrown away. Before the clean-up, the replacer was a variable at the top of the file. When the code moved to a function of its own, the variable moved along, into the function.

The code is correct and easy to read, and nothing in it looks expensive. That is why the review did not find it.

## Evidence

- `show` reports tens of kilobytes for each event, although a line of the report has fewer than 100 characters.
- In the profile by bytes, `strings.(*Replacer).build` and what it calls are at the top, below `report.escape`, with more than 95% of the total.
- The usual suspects are innocent. `fmt.Fprintf`, `Time.Format`, the sorting and the slice in `sorted` together need less than a kilobyte for each event.
- A CPU profile shows the same place twice: once for building the tables, and once for the garbage collector that cleans them up.

## Why this fix is enough

The replacer depends on nothing but constants, and it is safe for concurrent use. So one is enough for the whole program. The table is built on first use, and after that, `Replace` returns a string without special characters as it is, without an allocation.

The remaining allocations come from `Fprintf` and `sorted`. They could go too, at the price of less readable code. The goal is reached without that, so it stays as it is.
