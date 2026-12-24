# Capstone: mini-redis

Build a miniature Redis-like TCP server. This capstone exercises everything
from the concurrency tier in one place: `net` listeners, goroutine-per-
connection serving, protocol parsing, shared state behind a mutex, graceful
shutdown driven by `context`, and production-grade observability
(`net/http/pprof` + atomic counters).

This is a classic "real interview" shape: it is small enough to finish in
45–60 minutes but deep enough that every design choice has a follow-up
question attached to it.

## Wire protocol

A RESP-*inspired* subset. RESP proper uses `$<len>` bulk strings and `*<n>`
arrays for requests; we deliberately simplify requests to one text command
per line so the parser is a `bufio.Reader` loop, while keeping RESP-style
*responses* so the wire format still teaches type-tagged replies.

Request: one command per line, terminated by `\n` or `\r\n`. Tokens are
space-separated, so keys and values may not contain spaces (a documented
limitation — see Trade-offs).

```
PING              -> "+PONG\r\n"
SET key value     -> "+OK\r\n"
GET key           -> "$<len>\r\n<value>\r\n" or "$-1\r\n" when missing
DEL key [key ...] -> ":<n>\r\n" (count of keys that actually existed)
anything else     -> "-ERR <message>\r\n"
```

Rules:

- Command names are case-insensitive (`ping` works).
- Wrong argument counts return `-ERR ...`; an empty line returns `-ERR`.
- Errors never close the connection; the client may keep sending commands.
- One connection may carry unlimited sequential commands (keep-alive).
- A line may be at most 64 KiB long, terminator included. A longer one gets
  `-ERR line too long` and the connection is closed.

## API contract

Top-level package `miniredis`:

```go
srv := miniredis.NewServer()
go srv.ListenAndServe(ctx, "127.0.0.1:0")   // blocks until ctx is canceled
addr := srv.Addr()                           // nil until bound
stats := srv.Stats()                         // atomic-counter snapshot
go srv.ListenAndServePprof(ctx, "127.0.0.1:0") // pprof on a separate port
```

- `NewServer() *Server` — construct a server backed by an empty `Store`.
- `(*Server).ListenAndServe(ctx, addr) error` — bind, accept, serve. On
  `ctx` cancellation: close the listener, close all in-flight connections
  (unblocking their reads), wait for every handler goroutine to exit, then
  return `nil`. A listener failure unrelated to shutdown is returned.
- `(*Server).Addr() net.Addr` — the bound address (supports `:0` ephemeral
  ports, which the tests rely on).
- `(*Server).ListenAndServePprof(ctx, addr) error` — serve the
  `net/http/pprof` handlers (already registered on `http.DefaultServeMux`
  by importing the package) on a *separate* port; `nil` on graceful
  shutdown.
- `Server.IdleTimeout` and `Server.WriteTimeout` — how long a client may take
  to send its next complete command, and to accept one reply. `NewServer` sets
  them to 5 minutes and 10 seconds. Set them before `ListenAndServe`.
- `(*Server).Stats() Stats` — snapshot of `CommandsProcessed`,
  `ConnectionsTotal`, `ConnectionsActive`.

Backing store (build it here; do **not** import another capstone):

```go
s := miniredis.NewStore()
s.Set("k", "v")
v, ok := s.Get("k")
n := s.Del("k", "missing") // returns how many keys actually existed
```

## Requirements checklist

1. **Goroutine-per-connection**: `Accept` loop spawns one goroutine per
   client; each connection has its own `bufio.Reader` and read/execute/
   write loop.
2. **Thread-safe store**: a plain `map[string]string` guarded by
   `sync.RWMutex`. Reads (GET) take the read lock; writes take the write
   lock.
3. **Graceful shutdown**: `ctx` cancel → close listener → close tracked
   connections → `sync.WaitGroup` waits for all handlers → return `nil`.
   After shutdown, `Stats().ConnectionsActive == 0` and new dials are
   refused.
4. **Observability**: `sync/atomic` counters (commands processed,
   connections total/active) and a pprof HTTP server on a separate port.
5. **Bounded clients**: no client can make the server buffer without limit,
   and none can hold a connection open by sending or reading nothing.
6. **Race-clean**: every test passes with `-race`, which `make capstone` uses.

## Known limits of the reference

- **There is no connection cap.** Each connection costs a goroutine and a 64
  KiB read buffer, so enough clients can still exhaust memory.
- **Shutdown does not drain pipelined commands.** It closes connections at
  once. Commands that a client has sent but the server has not read are lost,
  and a reply in progress may be cut short.

## Design trade-offs (be ready to defend these)

- **Why a text request line instead of full RESP?** A `*3\r\n$3\r\nSET...`
  parser needs length-prefixed reading and state; the interview value is in
  the server architecture, not the tokenizer. Say this out loud, and name
  the limitation: no spaces or binary data in keys/values. The bulk-string
  *response* format shows you know the real protocol.
- **Why one mutex for the whole map?** Correct and simple. Follow-up:
  "how would you scale it?" → sharded maps (`N` stripe locks keyed by
  `hash(key) % N`), which is what Redis-adjacent systems do before going
  single-threaded-with-event-loop.
- **Why track open connections in a map instead of just closing the
  listener?** Closing the listener stops *new* connections but blocked
  `ReadString` calls on existing connections would hang forever; the
  `WaitGroup.Wait()` would never return. You must actively close in-flight
  conns to unblock their reads. This is the single most-missed piece.
- **Why `ReadSlice` and not `ReadString`?** `ReadString` grows its buffer
  until it finds a newline. A single client that sent 200 MiB without one grew
  the first version of the reference to 197 MiB of heap. `ReadSlice` stops at
  the size of the buffer.
- **Why is the read deadline set once per command?** A deadline that is renewed
  on every read lets a client hold a connection forever by sending one byte at
  a time.
- **Why pprof on a separate port?** Profiling endpoints are unauthenticated
  and can expose internals (goroutine stacks, heap). Never share a port —
  or a mux — with the data path.
- **Why `atomic.Int64` counters instead of expvar?** Both are acceptable;
  atomics are typed and cheap, expvar gives you a free HTTP endpoint.
  Mention expvar as the alternative.

## What the interviewer is listening for

- You state the **shutdown ordering** before writing code: listener, then
  conns, then wait — and you can explain *why* each step is needed.
- You know `Accept` returning an error after `Close` is expected, and you
  distinguish "closed because ctx canceled" (return `nil`) from a real
  failure (`errors.Is(err, net.ErrClosed)` / `ctx.Err()`).
- Your per-connection goroutine has a `defer` that unregisters the conn,
  decrements the active gauge, closes the conn, and calls `wg.Done()` — so
  counters can't leak even on panic-adjacent paths.
- `t.Cleanup`-style reasoning about goroutine leaks: after cancel, prove
  every goroutine exits (the `WaitGroup` is the proof; pprof's
  `/debug/pprof/goroutine?debug=1` is how you'd verify in production).
- You mention race-detector validation unprompted, and you know which
  fields are guarded by the mutex vs. which are atomic (and why mixing
  them is fine as long as each field has exactly one discipline).
- Bonus: you can talk about what real Redis does differently —
  single-threaded event loop, no mutex at all, expiry via active + passive
  eviction, `UNLINK` vs `DEL`.

## Stretch goals

- **Connection cap**: limit how many clients are served at once. Decide what
  the next one sees: a wait, an error reply, or a closed connection.
- **Draining shutdown**: finish the commands that have already been read
  before closing each connection, within a deadline.
- **Full RESP request parsing**: accept `*<n>\r\n$<len>\r\n...` arrays so
  the real `redis-cli` can talk to your server.
- **Key expiration**: `SET key value EX seconds` backed by a min-heap of
  deadlines (see the kv-store capstone).
- **Sharding**: split the store into `k` striped maps and measure the
  contention difference under `-race` + `go test -bench`.
- **Metrics endpoint**: serve `/debug/vars` (expvar) or a JSON `/stats`
  next to pprof.
- **Slow clients**: buffer replies instead of writing each one, and decide what
  to do when a client reads too slowly. (Redis has
  `client-output-buffer-limit`.)

## Files

- `server.go` — exercise stubs (`panic("TODO: implement ...")`). Make the
  tests green.
- `server_test.go` — acceptance tests: PING/PONG round-trip, SET/GET/DEL,
  unknown-command errors, 16 concurrent clients, graceful shutdown, limits and
  deadlines, stats, pprof endpoint, and a fuzz test. Red until you implement.
- `solution/` — reference implementation. It is graded with the same tests.
- `grade.json` — known-wrong versions that the tests must reject.

## Running

```sh
make capstone C=mini-redis               # your code: PASS, FAIL or TODO per test
go run ./tools/grade -unit mini-redis    # the reference solution
```
