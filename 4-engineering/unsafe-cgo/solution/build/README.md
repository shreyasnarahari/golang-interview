# The recommendation for `records`

Measured with Go 1.27.5 on linux/amd64, adding up the values of a record. The median of three runs, in ns per record:

| Values | `view` (unsafe) | `decode` into a slice, then add | `each`: decode one, add it |
|---|---|---|---|
| 16 | 38 | 56 | 36 |
| 1,024 | 2,300 | 3,770 | 2,290 |
| 65,536 | 148,000 | 249,000 | 147,000 |

**Recommendation: do not use `unsafe` here,** as long as the callers only go through the values.

- The view is 1.7 times as fast as copying all values first. That is the comparison that everybody makes, and it is the wrong one.
- Without a copy *and* without `unsafe`, it is just as fast. The compiler makes one load of `math.Float64frombits(binary.LittleEndian.Uint64(b[i:]))`. The time is the addition, not the decoding.
- So an API with an iterator, `func (rec Record) All() iter.Seq[float64]`, or with `At(i int) float64`, gives the same speed to those callers. It has no alignment, no byte order, and no slice that somebody could keep.

**When the view would pay off:** if a caller needs a `[]float64` as such, for a function that takes a slice, for a library in C, or for looking at a few values in a large record. Then the alternative is the copy, with 1.7 times the time and an allocation of the size of the record. I would add `Values` when such a caller comes, and not before.

What the version with `unsafe` costs: one function of three lines, six lines of reasons, two kinds of fuzzing, and a second path for the buffers that are not aligned. That second path is slower than `each`, so the performance depends on an address, which nobody can explain to a user.
