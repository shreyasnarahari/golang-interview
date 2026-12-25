# Quiz: does the client survive?

Eleven changes to a library, each with one line of a stranger's program. Then five small APIs with one flaw each.

```bash
make predict L=api-design     # writes quiz/predictions.json; replace each null
make measure L=api-design     # you need 13 of 16
```

The first eleven answers come from the compiler: the program changes a library and builds the client against both versions. The others are a matter of judgement, with reasons in [`../solution/quiz/README.md`](../solution/quiz/README.md).
