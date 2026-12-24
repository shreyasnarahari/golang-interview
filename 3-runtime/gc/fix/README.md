# Fix: the table that keeps the collector busy

[`scores.go`](scores.go) holds millions of small items that live for days. The garbage collector cannot know that. In each cycle, it follows every single pointer again.

**The gate:** after 300,000 calls of `Put`, the scannable heap (`/gc/scan/heap:bytes`) is at most half of the original's, and the package behaves as its comment says. Read that comment carefully. There is more than one way to get it nearly right.

```bash
make check L=gc
```
