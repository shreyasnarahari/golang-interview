# Topic 10 Hard Questions

### Q: Explain the GCShape stenciling model the Go compiler uses for generics, and why it is not C++-style monomorphization.
**Frequency**: rare-senior
**Why interviewers ask**: Senior candidates are expected to reason about the runtime cost model of generics, not just the syntax.
**Answer**: Go compiles each generic function/type once per *GCShape* — a class of types that can use the same machine code — rather than once per concrete type. Two types have the same GCShape if their underlying types are identical, or if both are pointers. **[implementation, Go 1.27]** So `*int`, `*string` and `*Node` share one stenciled function body, and `int` shares one with `type UserID int`. `int`, `uint`, `float64`, `string` and each distinct `struct{...}` get their own. Type-specific information (sizes, how to call methods, how to compare) is passed at runtime via a *dictionary* argument, so a single stencil serves many types. This is deliberately not full monomorphization: binaries stay far smaller (no exponential instantiation bloat) at the cost of some indirection — method calls and interface conversions on type parameters go through the dictionary and are harder to inline/devirtualize. Go 1.18+ uses this "dictionaries and gcshape stenciling" design from the proposal by the Go team.
**Follow-ups**: Which operations on a type-parameter value force dictionary lookups? How does this model affect inlining and benchmark numbers versus hand-written per-type code?

### Q: Since Go 1.27 a method can declare its own type parameters, e.g. `func (s Stack[T]) Map[U any](f func(T) U) Stack[U]`. Why did that take until 1.27, and what is still not allowed?
**Frequency**: rare-senior
**Why interviewers ask**: It reveals whether the candidate understands an actual implementation-driven limitation, and keeps up with the language.
**Answer**: What is still not allowed is a type parameter on an **interface** method. **[spec]** Go instantiates generic code at compile time, but a call through an interface is dispatched at run time through a method table. With generic interface methods, the compiler would need an entry in that table for every instantiation that some other package might ask for, or would have to generate code at run time, which the design rules out. For years that was the reason to have no generic methods at all. Go 1.27 separates the two questions: a generic method on a concrete type is called statically, much like a generic function that takes the receiver as its first argument, and it does not count towards satisfying an interface. Before 1.27, and whenever you need to work with many types, write a generic *function* (`func Map[T, U any](s []T, f func(T) U) []U`), as `slices` and `maps` do.
**Follow-ups**: How do interface method tables interact with generic instantiations? Given `type Mapper interface { ... }`, how would you let callers choose the result type without a generic interface method?

### Q: How do range-over-func iterators (Go 1.23) work mechanically — what is `iter.Seq`, what does `yield` returning `false` mean, and what happens on `break`?
**Frequency**: sometimes
**Why interviewers ask**: Iterators are the newest major language feature and interviewers use them to check whether a candidate keeps current with Go's evolution.
**Answer**: Since Go 1.23, `for range` accepts a function value. `iter.Seq[V]` is just `func(yield func(V) bool)`: the compiler lowers the loop into a call of your function, passing the loop body as `yield`. Each iteration invokes `yield(v)`; if the loop body finishes normally it returns `true` and you continue, but if the body executes `break` (or the loop otherwise terminates early), the compiler-generated `yield` returns `false` and your iterator must stop producing and return promptly — ignoring it is a bug that can leak resources or loop forever. The `iter` package provides `Seq`, `Seq2` (key/value), and adapters like `iter.Pull` (converting a push iterator into next/stop calls). The design lets any container expose iteration without allocating a separate iterator object.
**Follow-ups**: How would you write an iterator that must release a resource even when the caller breaks early (defer inside the Seq function)? What is the difference between `iter.Seq` and `iter.Pull`-style pull iterators?

### Q: What is the status of generic type aliases in current Go, and why were they harder than generic defined types?
**Frequency**: rare-senior
**Why interviewers ask**: It separates candidates tracking the actual language roadmap from those repeating Go 1.18-era limitations.
**Answer**: As of Go 1.24, generic type aliases are fully supported (they shipped experimentally behind `GOEXPERIMENT=aliastypeparams` in Go 1.23):
```go
type Set[T comparable] = map[T]struct{}
```
Unlike a generic *defined* type (`type Set[T comparable] map[T]struct{}`), an alias introduces no new type: `Set[int]` *is* `map[int]struct{}`, with identical identity, method set, and assignability. They were harder because aliases only create names, not types — a parameterized alias must be expanded at every use site while still recording the instantiation for type identity, reflection (`reflect` must not see a fake type), and export data across package boundaries, which required compiler and exporter work.
**Follow-ups**: When is an alias preferable to a defined generic type (hint: gradual refactoring, re-exporting another package's instantiation)? Can an alias declaration add methods? (No.)
