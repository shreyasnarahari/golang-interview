# Explain: unsafe and cgo

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. `p := uintptr(unsafe.Pointer(x))` in one line, `(*T)(unsafe.Pointer(p + 8))` three lines below. What can happen in between, and why does it work in your test?
2. A colleague uses `unsafe.String(&buf[0], n)` as a map key, to save an allocation. What do you ask?
3. Your tests are clean with `-race`, `-asan` and `go vet`. Which mistakes with `unsafe` can still be there?
4. C has to call a Go closure later, from another thread, perhaps several times. What do you pass on, and who frees it when?
5. A type has a cleanup with `runtime.AddCleanup` that frees its C object, and no `Close`. Name two problems.
