# Documents: the key

**18 points** altogether. A good review finds 11 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | The name is joined with the directory of the user without a check | `PUT /documents/..%2Fbob%2Fcv.pdf` overwrites a file of Bob. With more dots, any file of the server can be read or written. | `os.Root`, one for each user |
| 3 | `User` can return "", and nobody checks that | Without a login, one works in the root directory with the files of all users | 401, before anything else |
| 3 | The error of `ReadAll` is ignored | The connection breaks in the middle, and half a file replaces the good one, with the status 200 | Check it, and write to a temporary file that is renamed at the end |
| 2 | The body has no limit, and is in memory | One upload of 50 GB ends the process | `http.MaxBytesReader`, and `io.Copy` into the file |
| 2 | The browser gets the file as what it looks like | Somebody uploads HTML with a script, sends the link to Bob, and the script runs with his login | `Content-Disposition: attachment` and `X-Content-Type-Options: nosniff`, or another domain |
| 2 | `os.Create` empties the old file at once | Whoever downloads at that moment gets a part. After a full disk, both versions are gone. | A temporary file, `Sync`, `Rename` |
| 1 | After the 404, there is no `return` | An empty write that does no harm today, and an answer with two bodies after the next change | `return` |
| 1 | The answers contain paths and system errors | They show how the server is organised | A text of your own, and the error into the log |
| 1 | Directories have the mode 0777, and the error of `Close` is ignored | Other users of the machine can write there. Some file systems report a full disk only at `Close`. | 0700, and check `Close` |

**No defect:** That a user can overwrite their own file is wanted. `ReadFile` in `Download` is not elegant for large files, but `Upload` is where the size has to be limited.

A user can send `%2F`, and `PathValue` returns it decoded. Whoever relies on the router cleaning the path has overlooked that.
