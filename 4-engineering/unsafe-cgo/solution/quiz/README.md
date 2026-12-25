# Quiz: the reasons

**`vet-number`: yes, `vet-detour`: no.** `go vet` looks at the form of the conversion. With a pointer to the number, it does not recognise it any more. The program is wrong in both cases.

**`checkptr-detour`: no.** `checkptr` looks at addresses at the moment of a conversion or of arithmetic. It does not know that an object has been freed, and the detour contains no arithmetic. This program reads memory that belongs to nobody, and everything is silent.

**`vet-too-long`: no, `checkptr-long`: yes.** Here, the compiler inserts a check that the whole slice is in one object.

**`checkptr-add`: yes.** The result lies in an object to which none of the pointers in the expression belongs. If it had led into memory without any object, nothing would have been reported. And if the pointer to the second object had been in the same expression, the check would have accepted it as an origin.

**`checkptr-odd`: no, `checkptr-odd-ptr`: yes.** Most people expect the first one to be reported too. The check for alignment is only for types that contain pointers, because the collector would stumble over those. For numbers, you have to check yourself. On amd64 it even works. On other machines, it is slow or ends the program.

**`write-string`: yes.** Constants are in a part of the program that is mapped as read-only. `fatal error: fault`, and no `recover` helps. With a string from the heap, the write would succeed, which is worse.

**`cgo-plain`: no.** Memory without pointers may be passed on, for the time of the call.

**`cgo-nested`: yes, `cgo-pinned`: no.** `cgo argument has Go pointer to unpinned Go pointer`. The runtime looks into the memory that you pass on. It cannot protect what C reaches through it, unless you pin it.

**`cgo-kept`: no.** This is the rule that nobody checks, and so the one that hurts. The address may belong to something else by the time of the next call. Pin it until C has let go of it, or give it memory from C.

**`cgo-cost`: about 30 ns.** It was about 40 before Go 1.26. It makes no difference for a call that takes a microsecond, and all the difference for one that adds two numbers.
