# Answers: does it compile, and should it be generic?

| Question | Answer | Why |
|---|---|---|
| `int \| float64` with `UserID` | no | The constraint lists exactly two types. `UserID` is a different one, although it is made like `int`. |
| `~int \| ~float64` | yes | `~int` means every type whose *underlying* type is `int`. Without a reason against it, always write the tilde. |
| `==` with `any` | no | Not every type can be compared, and the body has to be right for all types that the constraint allows. |
| `Equal[any](1, 2)` | yes | Since Go 1.20, interface types satisfy `comparable`, although a comparison can fail at run time. |
| `Equal[any]` with slices | no | It compiles and panics: comparing two interfaces that hold slices is a run-time error. |
| a method with type parameters | yes | Allowed for methods of concrete types since Go 1.27. |
| the same in an interface | no | An interface would need a table with an entry for each possible `U`, and nobody knows them in advance. For the same reason, a generic method never satisfies a method of an interface. |
| write a report | interface | The function only needs `Write`. Different types behind one behaviour are exactly what `io.Writer` is for. `func Report[W io.Writer](w W)` would gain nothing. |
| reverse a slice | type parameter | The elements are only moved, and the type has to come out as it went in. With `[]any`, callers would have to convert each element twice. |
| mixed shapes | interface | The types differ *within one list*, at run time. `[]T` has a single `T`. |
| a cache | type parameter | The caller gets back a `User` and not an `any` that has to be asserted. The compiler checks both ends. |

A rule of thumb: an interface for different **behaviour**, a type parameter for the same code with different **types**. If you are not sure, write it for one type first.
