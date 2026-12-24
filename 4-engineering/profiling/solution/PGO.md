# Result: what the profile was worth

Go 1.27.5, linux/amd64, Intel i5-10300H, five runs of each program, one after the other:

| | median of the medians | range |
|---|---|---|
| without a profile | 277.6 ms | 277.0 to 281.5 |
| with a profile | 146.3 ms | 145.3 to 148.9 |

That is **47% less time**, and the ranges are far apart.

It would be wrong to expect this from other programs. This one does nothing but call small methods through an interface. With the profile, the compiler knows that the type behind it is nearly always `*sum` or `constant`. It tests for that type, calls the method directly, and inlines it. So the most expensive part of the program disappears.

In a service that spends its time on JSON, on hash maps and in the kernel, there is little of that. The [release notes of Go 1.22](https://go.dev/doc/go1.22#compiler) report 2 to 14% for a set of real programs. If you measure your own service and find 3%, that is a normal result. If the runs differ by more than that, you have found nothing yet, and should say so.

A profile has to come from real work. One from a test shows the test.
