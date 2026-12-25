# Settings: the key

**14 points** altogether. A good review finds 8 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | `Current` is written while requests read it | A data race, and with the maps it can be `fatal error: concurrent map read and map write` | A new value for each load, and an `atomic.Pointer` to it |
| 3 | A mistake in the file ends the process, by `log.Fatalf` | Somebody forgets a comma, and the service is down, although the old settings were fine | Log the error, and keep the old ones |
| 3 | `json.Unmarshal` writes into the settings that are there | A feature that was removed from the file stays on, because maps are merged. And if the file is damaged in the middle, half of the new settings apply. | Decode into a new value, and check it before it replaces the old one |
| 2 | A limit of 0 means 100 | A customer cannot be blocked | `n, ok := ...` |
| 1 | Unknown fields are ignored | A typing error in the name of a setting has no effect and no message | `DisallowUnknownFields` |
| 1 | All settings are written to the log | Passwords too, as soon as there is one among them | Log that they were loaded, or only the names of what has changed |
| 1 | `Timeout` is a number of nanoseconds in the file | Somebody writes 30, and means seconds | A type that reads "30s" |

**No defect:** The channel for the signals has room for one. That is right: two signals in a short time may become one. That `Watch` never ends is fine for a process with one configuration.

The third one is the hardest, because the code looks like every example of `json.Unmarshal`.
