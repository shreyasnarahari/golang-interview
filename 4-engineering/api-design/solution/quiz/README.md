# Quiz: the reasons

**`method-on-struct`: no.** Both embedded types now have a `Close` at the same depth, so `s.Close` is ambiguous. Even a new method can break somebody. The Go 1 promise accepts that risk, and so should you, because otherwise nothing could ever be added.

**`method-on-interface`: no.** Every implementation outside of your package lacks the method. An interface that others implement is finished on the day of its release. If you have to keep the possibility open, add an unexported method, so that nobody else can implement it.

**`field-unkeyed`: no, `field-keyed`: yes.** That is why `go vet` complains about literals without names for structs from another package.

**`field-comparable`: no.** A struct is comparable if all of its fields are. With a slice in it, it can be no map key any more, and `==` does not compile. A string field would have been fine.

**`variadic-call`: yes, `variadic-value`: no.** The call looks the same, but the function has another type. That is rare in clients, and common in tests, which replace constructors by their own.

**`wider-parameter`: yes.** An `*os.File` is an `io.Reader`. As a function *value*, it would break like the one above.

**`concrete-result`: no.** `r` now has the type `*lib.File`, and no `strings.Reader` fits into it. With `var r io.Reader = lib.Open()`, it would have worked.

**`type-parameter`: no.** A generic function without type arguments is not a value: the compiler cannot infer `T` from nothing. Calls such as `lib.Max(1, 2)` still work.

**`constant-in-the-middle`: no.** It compiles, and that is the trap. The numbers behind the new one have changed, and files, databases and other processes still have the old ones. Add at the end, or write the numbers down.

## The five APIs

**`flaw-scanner`: hides an error.** A list that is cut off looks like a complete one. `bufio.Scanner` has the same form, with `Err`, and everybody forgets it at least once. An `iter.Seq2[string, error]` makes it harder to forget.

**`flaw-buffer`: shares its memory.** The first message changes when the second one is encoded. Either copy it, or let the caller bring the memory (`AppendTo(dst []byte) []byte`), or write into the comment "valid until the next Encode". The last one is the weakest.

**`flaw-init`: can be called in a wrong order.** What is needed belongs into the constructor: `NewServer(store Store)`. Then the wrong order does not compile.

**`flaw-registry`: leaves open who may use it at the same time.** There is an exported map without a lock, and not a word about goroutines. A web server will call `Lookup` from many. The field cannot be protected later, because clients write into it.

**`flaw-save`: asks for more than it needs.** It needs an `io.Writer`. With `*os.File`, a test needs a real file, and nobody can write a report to a network connection.
