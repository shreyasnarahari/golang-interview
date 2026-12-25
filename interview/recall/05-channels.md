# Goroutines and channels

### 05.01 What is the difference between a goroutine and an OS thread?

Level 1

### 05.02 What is the difference between a buffered and an unbuffered channel?

Level 1

### 05.03 Describe the behavior of send, receive, and close on nil, closed, and open channels.

Level 2

### 05.04 If multiple `select` cases are ready, which one runs?

Level 2

### 05.05 Explain the internal `hchan` structure in the Go runtime.

Level 3

### 05.06 Walk through what the runtime does for an unbuffered send `ch <- v` when a receiver is already waiting.

Level 3

### 05.07 How do goroutine leaks actually manifest in a long-running server, and how do you systematically hunt one?

Level 3
