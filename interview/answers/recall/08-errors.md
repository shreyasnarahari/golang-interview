# Errors: answers

### 08.01

It prints `false true`. `==` compares interface values directly: the outer error is a `*fmt.wrapError` holding the sentinel inside, so it is not equal to `os.ErrNotExist`. `errors.Is` unwraps the chain — outer error → `os.ErrNotExist` — and finds a match at the second level. Rule of thumb: use `==` only when you are certain the error was never wrapped (rare across package boundaries); otherwise use `errors.Is`.

**Then ask:** What concrete type does `fmt.Errorf("...: %w", err)` actually return? How would the answer change with `errors.Join(os.ErrNotExist, io.EOF)`?

### 08.02

Use a sentinel (`var ErrX = errors.New(...)`) when callers only need to know *that* a condition occurred. Define a custom type when callers need structured context to react programmatically:
```go
type ValidationError struct {
    Field string
    Msg   string
}
func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }
```
Callers extract it with `errors.As`. Guidelines: keep the taxonomy small and part of your documented API (every exported error is a compatibility promise); implement `Error()` on the pointer receiver if the type carries mutable state or you want nil-checkable semantics; do not export error types callers have no reason to inspect.

**Then ask:** Why does exporting an error type become an API compatibility commitment? Should `Error()` go on the value or pointer receiver, and why?

### 08.03

`errors.As(err, target)` needs to *write* the found error into your variable, so `target` must be a non-nil pointer to either a type implementing `error` or to any interface type. Typical usage:
```go
var pathErr *os.PathError
if errors.As(err, &pathErr) {
    fmt.Println(pathErr.Op, pathErr.Path)
}
```
`errors.As` panics (not returns false) if `target` is nil, is not a pointer, or points to a type that neither implements `error` nor is an interface — these are programmer errors caught immediately. Note the double indirection in `&pathErr`: the outer pointer lets `As` set your `*os.PathError` variable.

**Then ask:** Why use a `var x *T; errors.As(err, &x)` pattern instead of a type assertion? What happens when a custom error defines its own `As(any) bool` method?

### 08.04

An `error` interface value is nil only when both its type and value words are nil. Returning a typed nil pointer stores a non-nil type word, so `err != nil` is true even though the pointer is nil:
```go
type AppError struct{ Msg string }
func (e *AppError) Error() string { return e.Msg }

func lookup() error {
    var e *AppError // nil
    if notFound {
        return e // BUG: non-nil interface wrapping a nil pointer
    }
    return nil
}
```
`err != nil` passes, and calling `err.Error()` panics (nil pointer dereference) unless the method guards against nil receivers. Prevention: declare the return path as the interface (`return nil` literally), run `go vet`/staticcheck which flag some cases, and if the API must return the concrete type, make `Error()` nil-receiver-safe and document it.

**Then ask:** Why doesn't `go vet` catch every instance of this? How does this interact with `errors.Is(err, nil)`?

### 08.05

At each node of the unwrap chain, `errors.Is` checks, in order: (1) `err == target` if target is comparable, then (2) if the node implements `Is(error) bool`, calls it. `errors.As` similarly consults an `As(any) bool` method before falling back to reflection-based assignability. Use cases:
```go
type QuotaError struct{ Resource string }

func (e *QuotaError) Is(target error) bool {
    t, ok := target.(*QuotaError)
    return ok && t.Resource == "" // empty Resource matches any QuotaError
}
```
This lets callers match a *class* of errors while ignoring fields (`errors.Is(err, &QuotaError{})` matches any quota failure), mirroring how `os.ErrNotExist` matches many distinct underlying errors. Caution: `Is` must be reflexive and cheap — it runs once per chain node per query; also these methods make equality non-symmetric logic that is easy to get subtly wrong.

**Then ask:** Why must `Is` be reflexive (`e.Is(e)` should be true)? How would you design a match-by-code custom type like gRPC's status errors?

### 08.06

There are two unwrap forms: `Unwrap() error` (chain node, from `fmt.Errorf` with a single `%w`) and `Unwrap() []error` (multi node, from `errors.Join` or multiple `%w`). `errors.Is`/`errors.As` perform a preorder depth-first walk: they test the current node, then recurse into the single child or, for `[]error`, into each child in order, first match wins. Implications:
- A `nil` inside a joined `[]error` is harmless: `Join` drops nil inputs (and returns `nil` if every input is nil).
- A single type *cannot* implement both unwrap forms — Go forbids two methods named `Unwrap` differing only by return type, and embedding two types that each provide one makes the promoted method ambiguous, so neither interface is satisfied. Every node is either a chain node or a multi node.
- Matching can succeed against any leaf of the tree, so `errors.Is(joined, os.ErrNotExist)` is true if *any* constituent wraps it — design join sites so that "any match" is the semantics callers want.
- The joined error's `Error()` concatenates child messages with newlines; there is no built-in "give me all matches" API — you must walk `Unwrap() []error` yourself to collect them.

**Then ask:** In what order are children of `errors.Join(a, errors.Join(b, c))` visited? How would you collect *all* errors in a tree matching a target, given that `errors.Is` stops at the first?

### 08.07

A layered design:
```go
var ErrInsufficientFunds = errors.New("insufficient funds") // sentinel: business outcome

type Error struct {
    Code      Code // machine-readable enum: CodeRateLimited, CodeCardDeclined, ...
    Retryable bool
    Op        string
    Err       error // wrapped cause
}
func (e *Error) Error() string { return e.Op + ": " + e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }
```
- Callers use `errors.As(err, &sdkErr)` to read `Retryable`/`Code` for retry decisions, and `errors.Is(err, ErrInsufficientFunds)` for business outcomes they must surface.
- Sentinels for stable business conditions; the typed `Error` for operational metadata. Keep the exported surface tiny — every exported code is a compatibility promise.
- Optionally an `Is(error) bool` override so `errors.Is(err, &Error{Code: CodeCardDeclined})` matches by code regardless of other fields.
- For batch charges, aggregate per-item failures with `errors.Join` so callers can `As`-extract each item's `*Error`.
Emphasize: never encode retryability only in message text, and document which codes are stable.

**Then ask:** How would you version this error model as the SDK evolves? Where does `context.DeadlineExceeded` fit in the retry decision?

### 08.08

Two parts:
- *Unwrapping locally*: implement `Unwrap() error` on the custom struct so `errors.Is`/`errors.As` traverse it:
```go
type RetryableError struct{ Cause error }
func (e *RetryableError) Error() string { return "retryable: " + e.Cause.Error() }
func (e *RetryableError) Unwrap() error { return e.Cause }
```
- *Across the wire*: `Unwrap` cannot survive serialization — the concrete types don't exist on the client. So the wire format carries *stable identifiers*, not types: an error code enum (like gRPC `status.Code` or `cockroachdb/errors`-style markers), a message, and causal metadata. The client reconstructs typed errors from the code and re-attaches matchability via sentinels (`errors.Is(err, ErrTransactionRetry)`) or a code-matching `Is(error) bool` override. Principle: inside one process, use wrap chains and `Is`/`As`; across processes, use codes, and translate codes back into the local sentinel/typed taxonomy at the boundary.

**Then ask:** Why can't wrapped Go errors just be serialized with gob/JSON? How does gRPC's `status.FromError` fit this pattern?
