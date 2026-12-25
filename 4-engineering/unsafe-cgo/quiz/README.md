# Quiz: who notices?

Thirteen programs that misuse memory, or look as if they did, and one measurement.

```bash
make predict L=unsafe-cgo     # writes quiz/predictions.json; replace each null
make measure L=unsafe-cgo     # you need 10 of 14
```

All answers come from running `go vet` and the programs, with and without the checks. You need a C compiler. The reasons are in [`../solution/quiz/README.md`](../solution/quiz/README.md).
