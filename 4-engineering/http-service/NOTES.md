# An HTTP service that behaves when others do not

`http.ListenAndServe(":8080", handler)` is a working server and a bad one. It has no time limits, it accepts everything, and it dies in the middle of requests. What is missing is always the same: **a limit for everything that somebody else controls**, and an answer to "what happens when it is reached?"

## Limits towards clients

The zero value of `http.Server` waits for ever. **[documented]** Four fields matter:

| Field | Limits | Without it |
|---|---|---|
| `ReadHeaderTimeout` | the time until the end of the headers | a client that sends one byte per minute keeps a connection and a goroutine for days |
| `ReadTimeout` | headers and body together | the same with the body |
| `WriteTimeout` | from the end of the headers to the end of the answer | a client that does not read keeps everything that the handler holds |
| `IdleTimeout` | the pause between two requests on a connection | idle connections pile up |

`WriteTimeout` has to be longer than your own time limit for a request. When it applies, the connection is cut, and the client gets no status at all. For a single handler that needs longer, `http.ResponseController` can move the deadlines.

`http.MaxBytesReader` limits a body and returns a `*http.MaxBytesError`, so that you can answer 413. `MaxHeaderBytes` limits the headers.

## Reading JSON

`json.NewDecoder(r.Body).Decode(&v)` is more generous than most people think:

- It ignores unknown fields, so a typing error in an optional field has no effect and no message. `DisallowUnknownFields` changes that.
- It reads **one value** and leaves the rest. `{"a":1} garbage` is accepted. Check that `Token` returns `io.EOF` next.
- Names are matched without regard to case. **[documented]**
- A number that goes into an `any` becomes a `float64` and loses digits above 2^53. Decode into an integer field, or use `UseNumber`.
- A field that is missing and one that is `null` or zero look the same afterwards. Where the difference matters, as in a PATCH request, use a pointer or a type with its own `UnmarshalJSON`.

### `encoding/json/v2`

Since Go 1.27, there is a second version of the package in the standard library, and the first one is built on top of it. For new code, v2 is the better choice, because its defaults are stricter. **[documented]**

| | v1 | v2 |
|---|---|---|
| Names of fields | any case matches | only the exact name |
| The same name twice in an object | the last one wins | an error |
| Invalid UTF-8 | is replaced | an error |
| A `nil` slice or map | `null` | `[]` or `{}` |
| `omitempty` | leaves out `0`, `""`, `false` and empty lists | leaves out what is *empty in JSON*: `null`, `""`, `[]`, `{}`. A `0` stays. |
| `time.Duration` | a number of nanoseconds | an error, until the field says which format it wants |
| Order of map keys | sorted | not fixed, except with `Deterministic(true)` |
| Unknown fields | ignored | ignored, except with `RejectUnknownMembers(true)` |

`json.UnmarshalRead(r, &v)` reads to the end, and reports what is left over. So the trap with `Token` above does not exist there.

A name that occurs twice is more than untidy. If a proxy checks the first `"role"`, and your service uses the last one, somebody is an administrator. When you change from v1 to v2, the *readers* of your output notice it: `null` has become `[]`, and `n` is suddenly there with the value 0. To change slowly, v2 accepts options that bring back the old behaviour one by one.

## Writing HTML

`html/template` knows the structure of the page. It escapes the same value differently in text, in an attribute, in a URL and in a script. **[documented]** `text/template` does nothing of the kind, and has the same functions, so a wrong import is a security hole that compiles. Never pass user input through `template.HTML`. That type means "I have checked this".

A template writes while it runs. If it fails in the middle, the client has half a page and a status of 200. Render into a buffer first.

## The client side

`http.DefaultClient` has no timeout. **[documented]** Use one client of your own for each upstream, share it, and never create one per request, because the connections live in its `Transport`.

- **Two time limits:** one for each attempt and one for all of them. Pass them as contexts. `Client.Timeout` counts the reading of the body too.
- **Close the body in every case**, also for a status that you do not like. And read it to the end first, within reason, or the connection cannot be used again. **[documented]**
- `MaxIdleConnsPerHost` is 2 by default. With a hundred requests in parallel to one host, 98 connections are opened and closed all the time.
- An error from `Do` means that there was no answer. A 500 is not an error for the client.
- Repeat only what can succeed, and only what is harmless when done twice.

## Too many requests

If more comes in than you can handle, there are two possibilities. You can let it wait: then the queue grows, all answers get slower until they are useless, and the memory runs out. Or you can **refuse at once** what is too much, with 503 and `Retry-After`. Then those that are accepted get a fast answer. The limit is on the requests *in progress*. A semaphore with a `select` and a `default` is enough.

## Panics

`net/http` recovers a panic in a handler, logs it, and cuts the connection. The process goes on. **[documented]** This applies only to the goroutine of the handler. A goroutine that you started yourself takes the whole process down. The clients of all other requests notice that.

## Logs and metrics

`log/slog` writes structured lines. Put what identifies a request into the logger once (`log.With("request_id", id)`), and hand that logger on. One line per request, at its end, with method, path, status and duration is worth more than ten in between. An ID that comes from a client is input. Check it before it goes into the log.

For metrics, start with **RED**: rate, errors, duration. Add the number of requests in progress. It rises before anything else does.

## Databases

`database/sql` is a pool of connections, and not a connection. **[documented]** Three mistakes cause most of the trouble:

- **`rows` is not closed.** The connection stays busy. When the pool is empty, everything stops, without an error. `defer rows.Close()` directly after the check.
- **`rows.Err` is not checked.** `Next` returns false at the end and also when the connection breaks. Without the check, a short list looks complete.
- **A transaction has no end** on some path. `defer tx.Rollback()` directly after `BeginTx` covers all of them. After a `Commit`, it does nothing. **[documented]**

Use placeholders for values, never `Sprintf`. And set the four numbers of the pool, because their defaults fit nobody **[documented]**:

| | Default | Think about |
|---|---|---|
| `SetMaxOpenConns` | no limit | what the database allows, divided by the number of your processes. Without a limit, a busy moment opens hundreds, and the database refuses everybody. |
| `SetMaxIdleConns` | 2 | as many as are usually busy. With 2, a load of 20 closes and opens connections all the time. |
| `SetConnMaxLifetime` | for ever | some minutes, so that connections move to a new server behind the same name |
| `SetConnMaxIdleTime` | for ever | shorter than the time after which a firewall forgets a connection |

With a limit, there is a queue: whoever needs a connection waits for one, **as long as its context allows**. A call without a deadline waits for ever. So pass the context of the request to every call, and watch `db.Stats().WaitCount` and `WaitDuration`. When they rise, either the pool is too small, or somebody does not give connections back.

## Files that a client names

`filepath.Join("/uploads", name)` with the name `../../etc/passwd` leads out of the directory. To clean the path first helps against that, but not against a symbolic link in the directory, nor against one that somebody creates between your check and your `Open`.

`os.OpenRoot("/uploads")` returns an `*os.Root`, whose methods never leave the directory: not with `..`, not with an absolute path, and not over a link. **[documented, since Go 1.24]** Open it once, at the start. It is safe for several goroutines. For a single file, there is `os.OpenInRoot`. It does not help against files that are too large, and not against device files, so ask `Stat` before you read, and limit the size.

## Shutting down

A process gets `SIGTERM`, and some 30 seconds later `SIGKILL`. In between, in this order:

1. **Say that you are leaving:** the readiness check fails. The load balancer needs some seconds to notice, and meanwhile sends more requests. Answer them.
2. **Close the listener**, and wait for the requests in progress. `Server.Shutdown` does both. **[documented]** Give it a context with a deadline, and not the one that has just been cancelled.
3. **Close what the handlers use:** the database, the audit log, the queues. Not earlier. This is the mistake that nobody notices, because the last requests of a deployment fail so quietly.
4. Exit with 0.

Readiness and liveness are different questions. "Do not send me anything" is no reason to kill the process.

## What you may rely on

**Guaranteed:**

- `Shutdown` closes the listener first, then waits for active connections. It does not wait for hijacked ones, such as WebSockets.
- The context of a request ends when the client disconnects or the handler returns.

**True today, but not promised:**

- The defaults of `http.DefaultTransport`.
- How soon the server notices that a client has gone.
- The order in which v2 of `encoding/json` writes the keys of a map.

## Read next

- [`net/http`](https://pkg.go.dev/net/http), the comments on `Server`, `Client` and `Transport`
- [So you want to expose Go on the Internet](https://blog.cloudflare.com/exposing-go-on-the-internet/)
- [`encoding/json`, "Migrating to v2"](https://pkg.go.dev/encoding/json#hdr-Migrating_to_v2), and [Traversal-resistant file APIs](https://go.dev/blog/osroot)
- [Structured Logging with slog](https://go.dev/blog/slog) and [Accessing databases](https://go.dev/doc/database/)
