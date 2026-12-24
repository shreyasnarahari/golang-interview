# Diagnosis

## Root cause

The store sorts bytes as unsigned numbers, and `Time` is signed. In two's complement, the highest bit of a negative number is 1. `uint64(k.Time)` keeps the bits, so -1 becomes the largest unsigned number of all. Every time before 1970 sorts after every time since.

Big-endian order is right, and it is necessary. It makes byte order equal to *unsigned* numeric order, and no more than that.

## Evidence

- `show` prints 1970, 1999 and 2026 first, and 1950 and 1969 after them. Among themselves, both groups are in the right order. The break is exactly at zero.
- The last eight bytes of a key for 1969 begin with `ff`, those of 1970 with `00`.
- Reading a single key works, because `Decode` turns the same bits back into the same number. That is why no test of the round trip could find this.

## Why this fix is enough

Flipping the highest bit adds 2^63 to every value, without an overflow. This maps the range of `int64` to the range of `uint64` and keeps the order of any two numbers. The same operation undoes it in `Decode`. The other two fields are unsigned already.

The code is only half of the repair. Keys that are already in the store have the old format, and the new `Decode` reads them wrongly. They have to be migrated, or the format needs a version in the key.
