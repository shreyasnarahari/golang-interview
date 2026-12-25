# Import: the key

**17 points** altogether. A good review finds 10 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | After an error in one file, the loop goes on, and at the end everything is committed | The lines before the mistake are in the database. The comment promises the opposite. | Return the error, and roll back |
| 3 | The query is made with `Sprintf` from the content of the file | SQL injection. And a product with an apostrophe ends the import. | Placeholders: `VALUES (?, ?)` |
| 3 | The error of `ParseFloat` is ignored | A price that cannot be read becomes 0, and the product is free | Check it, with the number of the line in the error |
| 2 | `lines.Err()` is not checked | A line of more than 64 KiB, or an error of the disk, ends the file silently. The rest is missing. | `if err := lines.Err(); err != nil` |
| 2 | There is no `Rollback` on the early returns | The connection stays in the transaction, and is missing in the pool | `defer tx.Rollback()` right after `BeginTx` |
| 2 | `int(price*100)` with a `float64` | 19.99 becomes 1998 cents, because the product is 1998.9999… | Parse whole numbers, or round with `math.Round` |
| 1 | `defer f.Close()` in a loop | All files stay open until the end | A function for each file |
| 1 | CSV is split at commas | A name with a comma in quotes becomes two fields | `encoding/csv` |

**No defect:** One transaction for all files is right, because the import should happen as a whole. A `Scanner` is fine for reading lines, if one checks `Err`.

Compare the comment with the code, sentence by sentence. "Nothing of it should be imported" is the test case that nobody has written.
