# Diagnosis

## Root cause

`Scanner.Bytes` returns a part of the scanner's own buffer. The documentation says that a later call of `Scan` may overwrite it. `bytes.TrimSpace` and `bytes.Cut` do not copy either. So every record points into the same array. When the scanner has used up its buffer, it moves the rest to the front and reads new data over the old lines. The records of those lines then show whatever is there now.

Small files fit into the buffer, which starts with 4 KiB. It is never overwritten, and the program looks correct.

## Evidence

- In `show`, 10 and 100 records are right, and with 500, a part of them is wrong. The limit is where the input exceeds 4 KiB.
- The wrong records contain names that belong to *later* lines, or a mixture of two lines. The last records are always right.
- `-race` is silent, because there is only one goroutine.
- With `lines.Text()` instead of `lines.Bytes()`, everything is right, because `Text` makes a copy.

## Why this fix is enough

The two values that outlive the loop are copied, at the moment when they are stored. Everything else is used only until the next `Scan`, and may still point into the buffer. Skipped lines cost no allocation.

Cloning the whole line once would save one allocation for each record. But then `Name` and `Value` would share an array, and a caller who appends to a name would write over the colon and the value. The contract allows the caller to change the records.
