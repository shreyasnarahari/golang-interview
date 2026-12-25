# Code review

Ten programs. All of them compile, `go vet` finds nothing, and they pass a quick test. Each has six to nine defects.

**15 minutes for each.** Write a list as you would for a colleague: where, what happens, how bad it is, and how to repair it. The worst one comes first. Say what is *not* a defect, too, if you had to think about it.

Then compare it with the key in [`../answers/code-review/`](../answers/code-review/), and score yourself:

- The points in the key for each defect that you have found, with its consequence. Half of them without the consequence.
- Minus one point for each "defect" that is none.
- You are done with a program at 60% of the points, if all defects with 3 points are among them.

| | The program | Key |
|---|---|---|
| 01 | [sessions](01-sessions/sessions.go) of a web application | [key](../answers/code-review/01-sessions.md) |
| 02 | [import](02-import/importer.go) of prices from CSV files | [key](../answers/code-review/02-import.md) |
| 03 | [thumbnails](03-thumbnails/thumbs.go) of images from the web | [key](../answers/code-review/03-thumbnails.md) |
| 04 | [offers](04-offers/offers.go) from many shops at once | [key](../answers/code-review/04-offers.md) |
| 05 | [settings](05-settings/settings.go) that are read again after a signal | [key](../answers/code-review/05-settings.md) |
| 06 | [transfer](06-transfer/transfer.go) of money between accounts | [key](../answers/code-review/06-transfer.md) |
| 07 | [documents](07-documents/documents.go) that users upload | [key](../answers/code-review/07-documents.md) |
| 08 | [parallel map](08-parallel/parallel.go), a helper that everybody uses | [key](../answers/code-review/08-parallel.md) |
| 09 | [webhooks](09-webhooks/webhooks.go), signed | [key](../answers/code-review/09-webhooks.md) |
| 10 | [nightly jobs](10-nightly/nightly.go) | [key](../answers/code-review/10-nightly.md) |

**Four questions that find most of it:** What does the comment promise, and is it so? What does somebody else control? What if two come at the same time? What if this line fails, and who hears about it?

The worst defects are not only claimed: [`../answers/code-review/proof/`](../answers/code-review/proof/) has tests that make them happen.
