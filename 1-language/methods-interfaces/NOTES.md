# Methods and interfaces: what a type can do

An interface is a list of methods. A type satisfies it by having them, without saying so. **[spec]** So the consumer defines the interface, and the type does not even have to know about it. Small interfaces are the useful ones: `io.Reader` has one method, and half of the standard library fits together because of it.

## Method sets

- The methods of a type `T` are those with a value receiver.
- The methods of `*T` are those with a value receiver **and** those with a pointer receiver. **[spec]**

If `Inc` has a pointer receiver, then `*Counter` satisfies `interface{ Inc() }`, and `Counter` does not. The reason is not a formality. An interface holds a *copy* of the value. `Inc` on a copy would count somewhere, and nobody would see it. So the compiler does not allow it.

`c.Inc()` still works for a variable `c` of type `Counter`, because the compiler writes `(&c).Inc()` for you. That needs an address. `m["a"].Inc()` and `newCounter().Inc()` do not compile, because an element of a map and the result of a function have none. **[spec]**

## Value or pointer receiver?

- The method changes the receiver: pointer.
- The type contains something that must not be copied, such as a mutex: pointer.
- It is a small value without identity, such as a time or an amount of money: value.
- Maps, functions and channels: value, because they are pointers already.
- **All methods of a type should have the same kind.** If one needs a pointer, use it for all.

## An interface value has two parts

It holds a **type** and a **value**. It is nil only if both are missing. **[spec]** From that follows the most famous trap in Go:

```go
func Validate() error {
	var e *MyError // nil
	return e       // an interface with the type *MyError and the value nil
}
```

`Validate() != nil` is true. The repair is to return the word `nil` where there is no error, and to use the type `error` for variables that you return. The other way round, a method with a pointer receiver can be called on a nil pointer. That is legal and sometimes useful.

Two interface values are equal if types and values are. Comparing two with the same type that cannot be compared, such as a slice, compiles and **panics** at run time. **[spec]**

## Asking for more

`w, ok := r.(io.WriterTo)` asks whether the value inside can do more. `io.Copy` does this to avoid a buffer. It has a consequence for wrappers: a wrapper that has only `Read` hides what the value below can do. One that always has `WriteTo` claims something that may not be true. If it matters, return different types for the different cases.

## Embedding is not inheritance

A field without a name is **embedded**. Its fields and methods are *promoted*: they can be used as if they belonged to the outer type, and count for its method set. **[spec]**

- A method of the inner type gets the inner value as its receiver. It knows nothing about the outer one. There is no `virtual`.
- A method of the outer type with the same name **hides** the inner one. You can still call it as `m.Base.Close()`.
- If two embedded types have the same method at the same depth, the name is **ambiguous**. That is an error only if somebody uses it. The type then just does not have this method. **[spec]**
- Everything that is embedded becomes part of your API. An embedded `sync.Mutex` gives all users `Lock` and `Unlock`. Use a named field.
- Embedding an *interface* in a struct is a good way to change one method and pass on the others. If the field is nil, the others panic.

## Define interfaces where they are used

Accept interfaces, return concrete types. The function that needs "something with `Get`" declares an interface with `Get`. Then a test can bring its own version, and nobody has to import anything. An interface with one implementation, next to that implementation, is usually just one more file.

Adding a method to an exported interface breaks everybody who implements it. Adding one to a struct breaks nobody.

## Reflection and struct tags

`reflect` shows at run time what an interface value contains: the type, the kind, the fields, the tags. JSON, databases and configuration work that way. Three rules cover most of it:

1. From an interface to a `reflect.Value` with `ValueOf`, and back with `Interface`.
2. To change something, you need a pointer: `ValueOf(&x).Elem()`. The `Value` of a copy cannot be set, and `Set` panics.
3. Fields that are not exported can be read and not set.

`Kind` says what a type is made of, and `Type` says what it is. `time.Duration` has the kind `Int64` and a type of its own. A tag is a string that nobody checks at compile time, except for `go vet`, which knows the usual format.

Reflection is slow compared with normal code, gives up the help of the compiler, and hides uses from every tool. Good places for it are libraries that work with types they do not know. If you know the types, write the code, use a type parameter, or generate it.

## What you may rely on

**Guaranteed:**

- The rules for method sets, promotion and equality.
- That an interface holds a copy of the value.

**True today, but not promised:**

- That an interface is two words, and when a conversion to one allocates.

## Read next

- [Method sets](https://go.dev/ref/spec#Method_sets) and [Struct types](https://go.dev/ref/spec#Struct_types) in the specification
- The documentation of [`io.Reader`](https://pkg.go.dev/io#Reader), word by word
- [The Laws of Reflection](https://go.dev/blog/laws-of-reflection)
