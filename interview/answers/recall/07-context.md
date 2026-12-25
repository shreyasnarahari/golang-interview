# Context: answers

### 07.01

Context keys are compared by both type and value. Using plain strings (e.g. `"userID"`) lets two unrelated packages that happen to pick the same string overwrite each other's values. A package-local unexported type makes collisions impossible:
```go
type ctxKey int

const userIDKey ctxKey = iota

ctx = context.WithValue(ctx, userIDKey, id)
```
Since the type is unexported, no external package can construct a colliding key. (An exported helper like `UserFromContext(ctx)` then provides typed access.)

**Then ask:** What should (and should not) be stored in context values? How does `Value` lookup walk the context chain?

### 07.02

Only for **request-scoped data that transits process and API boundaries**, not for optional function parameters: trace/span IDs, auth tokens, request IDs, and similar metadata. If a value is required for the function to do its job, it should be an explicit parameter — hiding it in a context removes type safety (everything is `any`), makes dependencies invisible, and forces nil-checks. A good litmus test: would the program be just as correct if the value were absent? If not, make it a parameter.

**Then ask:** Why did the designers type keys and values as `any` instead of making context generic? What is the lookup cost of `ctx.Value` in a deep chain?

### 07.03

It compiles and never prints "canceled": `Background().Done()` returns a **nil channel**, and receiving from a nil channel blocks forever, so that case is simply never selectable (a nil channel in a `select` case is effectively disabled — no deadlock, the other cases still run). The subtle risk is the reverse: a `select` that *only* waits on `ctx.Done()` of a background context deadlocks silently. This is also why `context.WithoutCancel` contexts (whose `Done()` is nil) must never drive a cancellation loop.

**Then ask:** How would you guard code that must work with both cancelable and non-cancelable contexts? What does `Err()` return for a background context?

### 07.04

`WithoutCancel(parent)` returns a context that keeps the parent's **values** but is detached from its cancellation: `Done()` returns nil, `Err()` and `Deadline()` report nothing, and `context.Cause` returns nil even after the parent is canceled. The classic use case is finishing work that must outlive a canceled request — e.g. flushing metrics, audit logging, or a fire-and-forget notification after an HTTP handler's context is canceled:
```go
detached := context.WithoutCancel(ctx) // keeps trace ID, drops cancellation
ctx2, cancel := context.WithTimeout(detached, 5*time.Second)
```
Before Go 1.21 people re-created a bare `Background()` context and lost all request-scoped values.

**Then ask:** Why is it still a good idea to wrap the detached context in `WithTimeout`? What happens to values stored by ancestors when the parent is canceled?

### 07.05

`WithCancel` builds a `cancelCtx` and `propagateCancel` registers it in the nearest parent cancelCtx's `children` map (under the parent's mutex). Calling `cancel()` on a node: stores `err` atomically (first call wins, later calls are no-ops), closes the `done` channel, then recursively cancels every child with `removeFromParent=false`, and finally removes itself from its parent's `children` map. Details worth knowing:
- The `done` channel is created **lazily** on first `Done()` call and stored in an `atomic.Value`, because an atomic load is much cheaper than a mutex in hot paths; canceling a context nobody watches stores a pre-closed channel sentinel instead.
- Because a child unregisters itself when canceled, `defer cancel()` in a call chain also keeps the parent's `children` map from growing.
- Value lookup (`Value`) is a **linear walk up the tree** — O(depth) per call — so deep `WithValue` chains are a hidden cost.

**Then ask:** What happens to goroutines blocked on `ctx.Done()` if `cancel` is never called and the parent is long-lived? Why is the first `cancel` call the one that sticks?

### 07.06

`WithCancelCause` returns a `CancelCauseFunc` accepting an error that explains the cancellation; `context.Cause(ctx)` retrieves it. Semantics: the **first** cancellation of the context (or a parent) sets the cause, later causes are ignored. If canceled with a plain `CancelFunc` (no cause), `Cause(ctx)` falls back to `ctx.Err()`. So `ctx.Err()` is always `Canceled`/`DeadlineExceeded` (the *mechanism*), while `Cause(ctx)` can carry a domain error (the *reason*):
```go
ctx, cancel := context.WithCancelCause(parent)
cancel(errShardUnavailable) // from another goroutine on failure
// elsewhere:
if err := context.Cause(ctx); errors.Is(err, errShardUnavailable) { ... }
```
There are also `WithDeadlineCause`/`WithTimeoutCause` variants. Cause is stored on the cancelCtx and discovered by walking to the cancelCtx that actually fired.

**Then ask:** If the parent is canceled after the child already set a cause, which does `Cause` return on the child? Why keep `Err()` limited to the two sentinel values?

### 07.07

`AfterFunc(ctx, f)` arranges for `f` to run **in its own goroutine** after `ctx` is canceled; if already canceled, `f` starts immediately. It returns a `stop func() bool`: calling it unregisters `f` and returns true if it prevented the run; false means `f` already started (or was already stopped). Critically, `stop` does **not** wait for a running `f` — if you need to know `f` finished, coordinate explicitly (channel/`WaitGroup`). It replaced the idiomatic-but-leaky pattern:
```go
// old: one goroutine per registration, blocked until ctx done
go func() { <-ctx.Done(); cleanup() }()

// new: no goroutine until cancellation actually happens
stop := context.AfterFunc(ctx, cleanup)
```
Multiple `AfterFunc` calls on one context are independent. If the context type has an `AfterFunc` method, the custom implementation is used.

**Then ask:** Why does running `f` in a fresh goroutine (rather than inline in the canceler) matter? What happens if `stop` is called concurrently with cancellation?

### 07.08

The effective deadline is the **minimum** — 2 seconds. `WithDeadline` checks `parent.Deadline()` first: if the parent's deadline is already earlier than the requested one, it skips creating a `timerCtx` entirely and returns a plain `WithCancel(parent)` (no new timer is allocated, since the parent's timer will fire first). Otherwise a `timerCtx` is created holding a `time.Timer` set to the child's deadline; canceling the child early stops that timer (which is why omitting `defer cancel()` leaks the timer until it fires). So per-RPC budgets can only **tighten**, never extend, the caller's remaining budget — a deliberate design that prevents a callee from outliving its caller's deadline.

**Then ask:** How should a client split a remaining deadline across sequential RPC calls? What does `Deadline()` return for a context derived from `Background()`?

### 07.09

`WithTimeout` allocates a `timerCtx` holding a `time.Timer` and registers the child in the parent's `children` map. If `cancel()` is never called: (1) the timer lives in the runtime's timer heap until it fires — at millions of requests with long timeouts that is real memory, and work to keep the heap ordered **[implementation, Go 1.27]**; (2) the child stays linked in the parent's map, so a long-lived parent accumulates dead children. Calling `cancel()` stops the timer immediately and removes the child from the parent. The idiom is:
```go
ctx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
defer cancel()
```
`defer` covers early returns and panics too. Note `cancel` is idempotent — only the first call does anything, so double-cancel is harmless.

**Then ask:** How would you detect this leak in a running service (pprof, timer counts)? Does the leak also occur with plain `WithCancel`?

### 07.10

`ctx.Err()` returns exactly one of two sentinels — `context.Canceled` (explicit cancel, or parent canceled) or `context.DeadlineExceeded` (a deadline in the chain fired) — and is nil while the context is live. Check with `errors.Is` since wrapped errors propagate. To distinguish *whose* deadline fired, compare the operation's own derived context against the parent: if `opCtx.Err() == context.DeadlineExceeded` but `parentCtx.Err() == nil`, it was our local budget; if the parent is also done, the caller gave up or a shared upstream deadline fired. Since Go 1.20, `context.Cause(ctx)` can carry the domain reason when cancellation came from `WithCancelCause` (first cause wins), falling back to `Err()` otherwise.

**Then ask:** Should a canceled-context error map to HTTP 499, 504, or 500 at the edge? Why must you check `ctx.Err()` before interpreting a partial result?
