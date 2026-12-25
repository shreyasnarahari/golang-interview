# Context

### 07.01 Why should context keys be custom unexported types instead of strings?

Level 2

### 07.02 When is it appropriate to use `context.WithValue`?

Level 2

### 07.03 What does this code do, and what is the subtle bug?

Level 2

```go
ctx := context.Background()
select {
case <-ctx.Done():
    fmt.Println("canceled")
case v := <-work:
    fmt.Println(v)
}
```

### 07.04 What is `context.WithoutCancel` (Go 1.21) and when would you use it?

Level 2

### 07.05 Explain how parent-child cancellation propagation works in `cancelCtx`.

Level 3

### 07.06 How do `context.WithCancelCause` and `context.Cause` (Go 1.20) work?

Level 3

### 07.07 What does `context.AfterFunc` (Go 1.21) do and why was it added?

Level 3

### 07.08 If a parent context has a 2-second deadline and a child is derived with `WithTimeout(parent, 10*time.Second)`, what is the child's effective deadline and how is it implemented?

Level 3

### 07.09 Why do you insist that `cancel()` always be called after `context.WithTimeout`, even on success paths?

Level 3

### 07.10 An operation failed and you have a context — how do you distinguish 'our caller gave up' from 'our own timeout fired' from 'we were explicitly canceled'?

Level 3
