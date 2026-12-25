# Errors

### 08.01 What does this print, and why?

Level 2

```go
err := fmt.Errorf("open config: %w", os.ErrNotExist)
fmt.Println(err == os.ErrNotExist, errors.Is(err, os.ErrNotExist))
```

### 08.02 When should you define a custom error type instead of using a sentinel error?

Level 2

### 08.03 Why must the target passed to `errors.As` be a non-nil pointer, and what panics otherwise?

Level 2

### 08.04 Why is a function that returns a typed nil pointer as `error` a bug, and how do you prevent it?

Level 3

### 08.05 How do the `Is(error) bool` and `As(any) bool` method overrides on custom error types work?

Level 3

### 08.06 How do `errors.Is`/`errors.As` traverse a multi-error tree from `errors.Join`, and what are the two `Unwrap` shapes?

Level 3

### 08.07 Design the error model for a payment-processing SDK. How do callers tell retryable from non-retryable failures?

Level 3

### 08.08 Errors from your distributed database cross RPC boundaries and arrive at the client as plain strings. How do you preserve matchability, and how do you implement unwrapping on your custom error types?

Level 3
