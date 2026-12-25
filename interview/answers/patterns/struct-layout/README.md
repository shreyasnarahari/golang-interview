# Smaller structs: answers

The code is in [`layout.go`](layout.go).

**What they look at:** the two rules, alignment of each field and of the whole struct, and an argument why descending alignment is the best order. Not only that it is.

**The usual mistakes:** sorting by size instead of alignment. It works for simple types, but a `[3]byte` has the size 3 and the alignment 1. The gap at the end is forgotten. An empty struct at the end costs a whole word.

## The three questions

1. No. Fields that belong together should stand together, for the reader. It pays off for a type of which there are millions, or that is in a large slice. `unsafe.Sizeof` in a test keeps the result. And the size classes of the allocator decide too: a struct of 40 bytes on the heap takes 48, so a saving from 48 to 40 brings nothing there.
2. If two goroutines write to two fields in the same cache line. Then each write takes the line away from the other core (false sharing), and padding between the fields helps. Also if fields that are used together are in different lines: order by use is then better than order by size.
3. Do without the pointers: they are 8 bytes each, and the collector has to follow them. An index into a slice takes 4. A string takes 16 bytes and its text, so store repeated ones once. Or turn it around, with a slice for each field: no gaps at all, and a loop over one field reads only that one.
