# The scheduler

### 10.01 What are G, M, and P in the Go scheduler?

Level 1

### 10.02 What is GOMAXPROCS and what does it default to?

Level 1

### 10.03 How does Go preempt a goroutine stuck in a tight CPU loop?

Level 2

### 10.04 What happens when a goroutine makes a blocking syscall?

Level 2

### 10.05 In what order does a P look for work when it becomes idle?

Level 2

### 10.06 What is `sysmon` and what does it do?

Level 2

### 10.07 What is the `runnext` slot in a P, and what are its trade-offs?

Level 3

### 10.08 Walk through what happens when a P's local run queue overflows its 256 slots.

Level 3

### 10.09 Why was SIGURG chosen for async preemption, and what does "safe point" mean here?

Level 3

### 10.10 What are the costs and risks of changing GOMAXPROCS at runtime?

Level 3

### 10.11 Your Go service runs in a Kubernetes pod limited to 2 CPUs on a 64-core node, and tail latency is terrible. What do you check first?

Level 3
