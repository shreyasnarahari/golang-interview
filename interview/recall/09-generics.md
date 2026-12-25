# Generics and iterators

### 09.01 Why does this fail to compile, and how do you fix it? `func Sum[T any](s []T) T { var total T; for _, v := range s { total += v }; return total }`

Level 2

### 09.02 A struct has a slice field, e.g. `type Row struct { Cells []string }`. Why can't it be used as `T` in `func Index[T comparable](...)` — and what changed in Go 1.20 about interface types satisfying `comparable`?

Level 2

### 09.03 Can you write a type switch on a value of type parameter type `T`? If so, how?

Level 2

### 09.04 Given `type Celsius int`, why does `Max[Celsius]` fail if `Max` is declared as `func Max[T int | float64](a, b T) T`, and how do you fix it?

Level 2

### 09.05 Explain the GCShape stenciling model the Go compiler uses for generics, and why it is not C++-style monomorphization.

Level 3

### 09.06 Since Go 1.27 a method can declare its own type parameters, e.g. `func (s Stack[T]) Map[U any](f func(T) U) Stack[U]`. Why did that take until 1.27, and what is still not allowed?

Level 3

### 09.07 How do range-over-func iterators (Go 1.23) work mechanically — what is `iter.Seq`, what does `yield` returning `false` mean, and what happens on `break`?

Level 3

### 09.08 What is the status of generic type aliases in current Go, and why were they harder than generic defined types?

Level 3
