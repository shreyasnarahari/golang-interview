# mirror: review

A review of [the design](DESIGN.md) with the [checklist](../REVIEW-CHECKLIST.md), and the author's answers. Notice the form: each finding is a sequence of events, and not an opinion. Like the system, the measurements in the answers are invented.

## Must change

**1. An empty source deletes the backup.** (Failures, last row; invariant 3)
The source disk is not mounted. `/Volumes/Photos` exists as an empty directory. The photographer runs `mirror -delete`. The walk succeeds and finds nothing, so every file is "only in the destination", and `mirror` deletes 900 GB. Invariant 3 is not even broken: the files really do not exist in the source at that moment. So the invariant is too weak, and the table has "nothing to copy" where the worst case of all belongs.
The same happens in a smaller way if a directory cannot be read: its files are missing in the list of the source.

> **Changed.** Deleting is a second phase. It begins only when the walk of the source has ended without a single error. If it would delete more than 10% of the files or everything, it asks, or needs `-force`. The new invariant 3: *A file is deleted only after a complete walk of the source without errors has not found it, and never more than the user has agreed to.*

**2. Exit code 0 without the data on the disk.** (Invariant 2)
A copier writes, renames, and goes on. Nothing in the design calls `fsync`. `mirror` ends with 0, the photographer pulls the plug of the USB disk. The names are there, and some files have the right length and no content. The next run sees the same size and time, and skips them for ever. That is worse than a missing file.

> **Changed.** Before the rename, the file is synced. The directories are synced at the end, before exit code 0 is returned. With small files that costs a lot: 310,000 syncs of 5 ms by 8 copiers are 3 minutes. That is acceptable for the first run. Invariant 1 now says "also after a power loss".

**3. Two runs at the same time.** (Invariant 1)
The run from yesterday still hangs on a broken connection. The photographer starts another. Both write `IMG_1.jpg.mirror-tmp`. One truncates the file while the other writes it, and whoever renames first publishes a mixture of both.

> **Changed.** A lock file in the destination, taken with `flock`, so that it ends with the process. The server takes it for its client.

## Should change

**4. A connection that is slow instead of dead.** (Failures, row 2)
"Error on write" needs an error. If the laptop on the other side is asleep, there is none for minutes, up to the limits of TCP, and all 8 copiers hang. The design has no limit in seconds anywhere.

> **Changed.** 30 seconds without progress on a connection end it. It is progress that counts and not the time for the whole file, because a file can have 50 GB.

**5. The same size and time do not mean the same content after a failure of a different kind.** (How it works, comparison)
Some cameras and tools write files with the time of the photo. If a photo is developed again with the same size, which happens with uncompressed formats, then `mirror` never notices. Invariant 2 promises "with the same content".

> **Changed the promise and not the program.** Invariant 2 now says "with the same size and time of modification", and the documentation explains when `-verify` is needed. To compare the content each time contradicts the requirement of 1 minute.

**6. One million entries in memory?** (Requirements, limits)
Two walks "in sorted order" need a sorted list for each directory. A directory with 1 million files needs about 1,000,000 × 2 × 150 bytes = 300 MB. The limit is 200 MB.

> **Not changed.** That is right, and the photographer's largest directory has 9,000 files. The requirement is now "200 MB if no directory has more than 100,000 files", and larger ones get a warning.

## Questions

**7.** The photo programs have files open in the source for hours. "Copy again, up to 3 times": and then?

> The file is listed as failed, and the exit code is 1. This was missing in the table.

**8.** Times of modification are exact to 2 seconds on FAT, and to 100 ns on NTFS. It is an open question in the document, but the requirement "continue without copying again" depends on it. How will you find out?

> Tried on that same afternoon with a USB stick: with exFAT, 40% of the files were copied again on each run. `mirror` now measures how exact the destination is, by writing a file and reading its time, and compares with that tolerance.

## The best attempt that failed

For invariant 1 without a power loss, I tried: kill between the write and the rename (only the temporary file is left), kill during the rename (atomic within a file system), and a source file that is replaced during the copy (the copier holds the old file open, notices the different time afterwards, and copies again). The invariant holds in all three cases.

## Verdict

**Go ahead after the changes 1 to 3.** The best idea is that there is no state besides the two trees. Continuing after an interruption needs no code of its own and so cannot be wrong. Keep that, also if somebody suggests a database later.

---

## What to take from this example

- The three worst findings come from one question: *what does the user believe now that is not true?* An empty directory, exit code 0, and a file name each said something that was not so.
- The author did not follow every finding. In 5 the promise changed, and in 6 the requirement. That is a good result, as long as it is written down.
- Finding 8 was an open question in the document, and answering it took an afternoon. Open questions on which a requirement depends come first.
- The review took one hour. Finding 1 after the first release would have taken somebody's photos.
