# Thumbnails: the key

**17 points** altogether. A good review finds 10 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | The server fetches any address that a user enters | It reaches what the user cannot: `http://localhost/admin`, or the metadata service of the cloud with its passwords (SSRF) | Only certain hosts, and a check of the IP address when connecting, in `Dialer.Control`, also after a redirect |
| 3 | `cache` is a map without a lock | `fatal error: concurrent map writes`, and the process is gone. Nothing can recover it. | A mutex, or better a real cache with a limit |
| 3 | After the error of `image.Decode`, there is no `return` | `img` is nil, and the next line panics | `return` |
| 2 | `ReadAll` without a limit, and an image can be 50,000 pixels wide in a small file | One request takes all of the memory | `io.LimitReader`, and `image.DecodeConfig` before decoding |
| 2 | `resp.Body` is never closed | Connections and goroutines pile up | `defer resp.Body.Close()` |
| 2 | `http.Get` has no time limit, and does not know the context of the request | A slow server keeps the handler for ever, also when the user has gone | A client of your own with a timeout, and `NewRequestWithContext` |
| 1 | The cache never forgets anything | The memory grows with every address | A limit on its size |
| 1 | The status is not checked, errors of others become 500, and their text goes to the user | A 404 is "image: unknown format", and the text shows internal addresses | 502 for errors of the other side, and a text of your own |

**No defect:** The error of the last `w.Write` can be ignored: the client has gone, and there is nobody to tell. `shrink` is slow and simple, and that is no defect as long as nobody has measured it.

Two questions find most of it: what does somebody else control here, and what if two requests come at the same time?
