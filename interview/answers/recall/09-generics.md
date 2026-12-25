# Generics and iterators: answers

### 09.01

`any` guarantees no operations, so `+=` is rejected: the compiler cannot know `T` supports addition. Fix it with a constraint whose type set only contains addable types, e.g. a union:
```go
type Addable interface {
	~int | ~int64 | ~float64 | ~string
}
```
or use `cmp.Ordered` if you also need comparisons. Every operator used on a type-parameter value must be valid for *every* type in the constraint's type set.

**Then ask:** Why does the union need `~int` instead of `int` if callers use `type Celsius int`? Could you use a method-based constraint here instead of a union?

### 09.02

Slices, maps, and funcs are not comparable with `==` (only to `nil`), and a struct/array is comparable only if all its fields/elements are, so `Row` is not comparable and cannot instantiate `T comparable`. Since Go 1.20 the spec was relaxed: *interface* types (like `any`) now satisfy `comparable`, so `Equal[any](a, b)` compiles — but it panics at runtime if both dynamic values are identical and non-comparable (e.g. `[]int`). The compiler accepts it because interfaces are "not strictly comparable": comparability depends on the dynamic type.

**Then ask:** How would you make `Index` work for `Row` anyway (hint: a method-based constraint or an `equal func(a, b T) bool` parameter)? What happens when you compare two interface values whose dynamic types differ?

### 09.03

Not directly — a value of type parameter type has no interface methods to switch on unless the constraint provides them. But you can convert to `any` first, which preserves the dynamic type at runtime:
```go
func Describe[T any](v T) string {
	switch x := any(v).(type) {
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return x
	default:
		return "unknown"
	}
}
```
This works but defeats most of the point of generics (per-case runtime dispatch); prefer constraining `T` or accepting a behavior interface when you need case analysis.

**Then ask:** Why is a type switch inside a generic function usually a design smell? What is the difference between converting `v` to `any` and calling a method declared on the constraint?

### 09.04

A plain type term `int` in a constraint matches *only* `int` itself, not defined types whose underlying type is `int`, so `Celsius` is excluded. Prefixing with `~` matches by underlying type:
```go
func Max[T ~int | ~float64](a, b T) T
```
Now `Celsius` is accepted, and inside the function `T`'s values still support `>` because every type in the type set does. Note the result keeps the caller's type — `Max(Celsius(3), Celsius(5))` returns `Celsius`, not `int`.

**Then ask:** Does `~int` also grant access to methods declared on `Celsius` inside the generic function? (No — only the constraint's methods are visible.) When would you deliberately *not* use `~`?

### 09.05

Go compiles each generic function/type once per *GCShape* — a class of types that can use the same machine code — rather than once per concrete type. Two types have the same GCShape if their underlying types are identical, or if both are pointers. **[implementation, Go 1.27]** So `*int`, `*string` and `*Node` share one stenciled function body, and `int` shares one with `type UserID int`. `int`, `uint`, `float64`, `string` and each distinct `struct{...}` get their own. Type-specific information (sizes, how to call methods, how to compare) is passed at runtime via a *dictionary* argument, so a single stencil serves many types. This is deliberately not full monomorphization: binaries stay far smaller (no exponential instantiation bloat) at the cost of some indirection — method calls and interface conversions on type parameters go through the dictionary and are harder to inline/devirtualize. Go 1.18+ uses this "dictionaries and gcshape stenciling" design from the proposal by the Go team.

**Then ask:** Which operations on a type-parameter value force dictionary lookups? How does this model affect inlining and benchmark numbers versus hand-written per-type code?

### 09.06

What is still not allowed is a type parameter on an **interface** method. **[spec]** Go instantiates generic code at compile time, but a call through an interface is dispatched at run time through a method table. With generic interface methods, the compiler would need an entry in that table for every instantiation that some other package might ask for, or would have to generate code at run time, which the design rules out. For years that was the reason to have no generic methods at all. Go 1.27 separates the two questions: a generic method on a concrete type is called statically, much like a generic function that takes the receiver as its first argument, and it does not count towards satisfying an interface. Before 1.27, and whenever you need to work with many types, write a generic *function* (`func Map[T, U any](s []T, f func(T) U) []U`), as `slices` and `maps` do.

**Then ask:** How do interface method tables interact with generic instantiations? Given `type Mapper interface { ... }`, how would you let callers choose the result type without a generic interface method?

### 09.07

Since Go 1.23, `for range` accepts a function value. `iter.Seq[V]` is just `func(yield func(V) bool)`: the compiler lowers the loop into a call of your function, passing the loop body as `yield`. Each iteration invokes `yield(v)`; if the loop body finishes normally it returns `true` and you continue, but if the body executes `break` (or the loop otherwise terminates early), the compiler-generated `yield` returns `false` and your iterator must stop producing and return promptly — ignoring it is a bug that can leak resources or loop forever. The `iter` package provides `Seq`, `Seq2` (key/value), and adapters like `iter.Pull` (converting a push iterator into next/stop calls). The design lets any container expose iteration without allocating a separate iterator object.

**Then ask:** How would you write an iterator that must release a resource even when the caller breaks early (defer inside the Seq function)? What is the difference between `iter.Seq` and `iter.Pull`-style pull iterators?

### 09.08

As of Go 1.24, generic type aliases are fully supported (they shipped experimentally behind `GOEXPERIMENT=aliastypeparams` in Go 1.23):
```go
type Set[T comparable] = map[T]struct{}
```
Unlike a generic *defined* type (`type Set[T comparable] map[T]struct{}`), an alias introduces no new type: `Set[int]` *is* `map[int]struct{}`, with identical identity, method set, and assignability. They were harder because aliases only create names, not types — a parameterized alias must be expanded at every use site while still recording the instantiation for type identity, reflection (`reflect` must not see a fake type), and export data across package boundaries, which required compiler and exporter work.

**Then ask:** When is an alias preferable to a defined generic type (hint: gradual refactoring, re-exporting another package's instantiation)? Can an alias declaration add methods? (No.)
