# Release: one program becomes two modules

[`greet/`](greet/main.go) is a program with a package `text` in it, which other teams would like to use. Turn it into two modules, and release both. It is graded by `TestRelease` in [`../build`](../build/README.md), which uses your own `Publish`.

What has happened so far: somebody has published `example.com/text` as v1.0.0, and then as v1.1.0. In v1.1.0, the greeting does not contain the name. Several people use it already.

**When you are done:**

1. `release/text` is the module `example.com/text`, as it will be published as **v1.1.1**. It works, and it retracts v1.1.0, with a reason that helps a stranger.
2. `release/greet` is the module `example.com/greet`. It has no copy of `text` any more, and needs v1.1.1.
3. `greet` can be installed on another machine with `go install example.com/greet@v1.0.0`. So its `go.mod` has no `replace`, and its `go.sum` is complete.

```bash
make try U=modules/build
```

**How to work on both at once:** with a workspace, `go work init ./text ./greet` in this directory. Think about what it hides from you, and delete it at the end.

**How to get a `go.sum`:** publish `text` into a proxy in a temporary directory, and run `go mod tidy` in `greet` with it:

```bash
go run ./4-engineering/modules/build/cmd/publish 4-engineering/modules/release/text v1.1.1 /tmp/proxy
cd 4-engineering/modules/release/greet
GOPROXY=file:///tmp/proxy GOSUMDB=off GOWORK=off go mod tidy
```

If you change `text` after that, its checksum changes, and the proxy refuses to publish v1.1.1 again. That is not a nuisance, but the point. Here you may delete `/tmp/proxy`. In the world, it would be v1.1.2.
