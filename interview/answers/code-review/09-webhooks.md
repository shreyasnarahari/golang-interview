# Webhooks: the key

**16 points** altogether. A good review finds 10 or more, and every defect with 3 points.

| Points | Defect | What happens | Repair |
|---|---|---|---|
| 3 | The body is read by the first attempt, and is empty for the others | The receiver gets an empty message, with the signature of the full one, and refuses it. No repetition ever succeeds. | A new request for each attempt, or `bytes.NewReader` directly: then `NewRequest` sets `GetBody` |
| 3 | The secret is written into the log | Everybody who can read the log can sign messages | Leave it out |
| 2 | Signatures are compared with `==` | The time shows how many characters are right, and so a signature can be guessed piece by piece | `hmac.Equal` |
| 2 | `resp.Body` is never closed | A connection is lost with each attempt | Close it in every case |
| 2 | Only 200 counts as a success, and everything else is repeated | With 204, the receiver gets the message five times. A 400 will still be a 400 later. | 2xx is a success. Repeat 429, 5xx and broken connections. |
| 2 | The signature has no time in it | Somebody who has recorded a message can send it again next year | Sign a time as well, and refuse old messages. And give each message an ID. |
| 1 | The pauses cannot be interrupted, begin with 0, and there is one after the last attempt | A shutdown waits for up to 10 seconds | A context, and a pause with jitter |
| 1 | `Verify` reads without a limit | A message of any size, before anybody knows who has sent it | `http.MaxBytesReader` |

**No defect:** HMAC with SHA-256 is right, and hex is as good as Base64. The error of `mac.Write` is always nil, and that is documented.

The first one hides behind `io.NopCloser`. Without it, `http.NewRequest` would have recognised the `bytes.Reader`, and could have started from the beginning for a redirect, but not for a second `Do`.
