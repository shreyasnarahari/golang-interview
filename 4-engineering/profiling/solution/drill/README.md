# Answers: which numbers can you trust?

| Question | Answer | Why |
|---|---|---|
| A, `Mix` | dead code | 0.26 ns is less than one cycle. The function is inlined, nobody uses its result, and the compiler removes it. What is left is the empty loop. With `for b.Loop()`, the compiler keeps the call. |
| B, `Sort` | the input changes | Only the first iteration sorts random numbers. All others get the slice that has just been sorted. It is a benchmark for sorted input. Copy the input in each iteration, and measure the copy separately. |
| C, `CountWords` | setup included | Each iteration builds a text of 24 KB. Do that once, before the loop. |
| D, `Reverse` | valid | `b.Loop` leaves out the setup and keeps the result alive. |
| `Search` | faster | 71% less time, and p is close to zero. The two sets of samples do not even overlap. |
| `Add` | no difference shown | `~` means that the difference is within the noise. This does not prove that there is none, only that 10 samples do not show one. |
| `Delete` | slower | 2.4% is little, and it is real: p is 0.001. Whether 0.12 ns matter is another question, and no statistics can answer it. |
| one sample | no difference shown | Two runs of the same binary easily differ by 3%. Without the spread, a difference means nothing. |
| more time | `validate` | The time went from 10 to 35 of 110 units. The profile of the new version alone shows `decode` at the top. Only the difference shows what has changed. |
| less time | `encode` | From 40 to 15 units. The total is the same, so a benchmark of the whole program finds nothing. |
| four counters | about 6 to 9 times | The counters share a cache line of 64 bytes. A core has to own the line before it can write to it. So the line travels between the cores for each addition, although the goroutines share nothing. This is **false sharing**. |

The last number depends on the machine. It is larger if the cores are on different chips.
