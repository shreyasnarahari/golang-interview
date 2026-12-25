# Nightly jobs: the key

**15 points** altogether. A good review finds 9 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | `lastRun` is the time at which the job *ended*, and the next run needs a distance of 24 hours | A job that takes a minute has run 23 hours and 59 minutes ago on the next day, and is left out. It runs every *second* day. | Compare the date, or note the time of the planned run |
| 3 | `zone` is stored and never used | The jobs run in the time zone of the server, which is UTC in most data centres | `now.In(s.zone)` |
| 2 | The error of `LoadLocation` is ignored | With a wrong name, or on a system without time zones, `zone` is nil, and `In(nil)` panics as soon as somebody repairs the second defect | Return it from `New` |
| 2 | The jobs run one after the other, while the lock is held | A job of three hours blocks `Add`, and lets the ticks for the others pass | Collect what is due under the lock, and run it outside, each in a goroutine |
| 2 | Hours are missed | Ticks come once per hour, counted from the start. If one is late or left out, the job waits until the next day. The same after a restart in that hour. | Calculate the next time, and sleep until then. On the start, look for what was missed. |
| 1 | There is no way to end it | A test cannot stop it, and a shutdown cuts a job in the middle | A context, and wait for what is running |
| 1 | A panic in one job ends the whole process |  | Recover it for each job, and log it |
| 1 | The change of the clocks is not considered | On one night, 2 o'clock does not exist, and on another it comes twice | Decide what should happen then, and write it down |

**No defect:** `time.Tick` cannot be stopped, but since Go 1.23 that is no leak any more. The read lock is enough for the map. `lastRun` is written only by the goroutine of the scheduler.

The first defect is the kind that no reader finds by looking, but everybody by calculating with one example. Take a job, take a time, and go through two days.
