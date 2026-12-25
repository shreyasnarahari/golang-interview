# mirror: design

An example of a design document, as it was *before* its [review](REVIEW.md). It has mistakes. Try to find them before you read on. The system is not one of the suggested projects, and it does not exist. The photographer and all numbers are invented.

*Status: in review.*

## What it is for

`mirror` keeps a copy of a directory on another disk or another machine. A photographer starts it in the evening, closes the laptop at some point, and continues the next day. Today they use a script around `cp`, and never know whether the copy is complete.

## Requirements

- Up to 1 million files and 2 TB (measured: the photographer has 310,000 files and 900 GB)
- After an interruption, continue without copying again what is there already
- A second run without changes takes less than 1 minute for 310,000 files (required)
- Saturate a network of 1 Gbit/s with files of 1 MB and more (required)
- Not more than 200 MB of memory (guessed)

**Not included:** copying in both directions, old versions of files, permissions of other users, special files. Symbolic links are copied as links.

## Invariants

1. Under its final name, the destination has either the old or the new content of a file, never a part.
2. If `mirror` ends with exit code 0, then every file in the source is in the destination, with the same content.
3. A file is deleted in the destination only if it does not exist in the source.
4. Nothing is ever changed in the source.

## Interface

```
mirror [-delete] [-verify] SOURCE DESTINATION
mirror -serve ADDRESS DIRECTORY      # on the other machine
```

`DESTINATION` is a directory or `host:port`. Exit code 0: complete. 1: some files failed, and they are listed. 2: nothing was done, because of the arguments or the connection.

## How it works

```
walk source ──► compare ──► [queue of files] ──► 8 copiers ──► destination
walk destination ─┘
```

- Two goroutines walk the trees in sorted order. The comparer goes through both lists like a merge: only in the source (copy), only in the destination (delete, with `-delete`), in both (compare size and time of modification, and copy if they differ).
- Eight copiers take files from a queue of 1,000 entries. A copier writes to `NAME.mirror-tmp`, sets the time of modification, and renames the file.
- `main` owns all of them with a group: the first error of a walk ends everything. An error with a single file is noted, and the others go on.
- An interruption (Ctrl-C) ends the walks and lets the copiers finish their file.

To continue, one simply starts it again. What was renamed has the right size and time, and is skipped.

## What can fail

| What fails | How do we notice? | What happens then? | Invariant | Test |
|---|---|---|---|---|
| The process is killed | – | temporary files stay, and the next run overwrites them | 1 | kill at random moments, and compare |
| The connection breaks | error on write | the file fails, try the next one | 2 | proxy that cuts the connection |
| The destination is full | `ENOSPC` | stop everything, exit code 1 | 1 | small file system |
| A source file cannot be read | error on open or read | note it, go on | 2 | file without permission |
| A source file changes while it is copied | size or time differ afterwards | copy it again, up to 3 times | 2 | writer in the background |
| The source is not there (disk not mounted) | the directory is empty | nothing to copy | – | – |

## Limits

The queue has 1,000 entries. A path may be up to 4,096 bytes. The server accepts one client.

## Alternatives

- **A database with a checksum for each file,** instead of size and time. It would find files that have changed without a new time. But the first run has to read 900 GB twice, and the database can disagree with the disk. `-verify` does this on demand, without a database.
- **Copying blocks that differ, like rsync.** Good for large files that change a little. Photos never change a little. More code, and more ways for a wrong result.

## How will we know that it works?

A model test creates random trees, changes them, kills `mirror` at random moments, and compares both sides at the end. The time for 310,000 files and the throughput are measured on the photographer's machine. While it runs, it shows files per second, bytes per second and the number of failures.

## Open questions

- Are the times of modification exact on both file systems?
