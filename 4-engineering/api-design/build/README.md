# Build: a package that others use already

[`notify.go`](notify.go) is version 1.0, and it works. Strangers have built on it. Eight of them are in [`clients_test.go`](clients_test.go), and each one relies on something else. Now three things are asked for: contexts, retries, and errors that say more. The contract is the comment at the top of the file.

```bash
make try U=api-design/build
```

**You may not change the clients.** They are in the same test binary, so if one of them does not compile, you get a compiler error instead of a result. Read it as a letter from a stranger.

The names of the new functions are given. How they fit into what is there is up to you. Before you write code, go through the three requirements and ask for each: which client would notice the obvious solution?

## Judge the result

The tests say that nothing is broken. They do not say whether the API is good. Give each line 0, 1 or 2 points, or let somebody do it who has not seen the package before. You are done at 11 of 14.

| | 2 points |
|---|---|
| **Names** | A caller guesses right what each function does, without reading its comment |
| **Comments** | They say when the function returns, which errors one can recognise, and who may call it at the same time |
| **Old and new** | Each old function says whether it is out of date, what to use instead, and *what is different* there |
| **Zero values** | The zero `Options` are explained, and the next field that somebody adds will not break that |
| **Surface** | Nothing is exported that no client needs. Nothing internal can be seen through a field, an error or a slice |
| **Honesty** | The comment says what may happen to a message when the context ends |
| **Next year** | You can say how you would add a priority to a message, without breaking a client |

The last one is the hardest. `Message` cannot get a new field.
