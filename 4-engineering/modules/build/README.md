# Build: a module proxy in a directory

The `go` command gets modules from a proxy, and a proxy can be a directory. You write [`Publish`](proxy.go), which puts a version of a module into it. Then you use it for [a release](../release/README.md).

```bash
make try U=modules/build
```

The tests start the real `go` command, on a "machine" that has an empty cache and knows only your proxy. `TestRelease` belongs to the second part, and fails until that is done.

The protocol is described in the [reference](https://go.dev/ref/mod#goproxy-protocol), and is smaller than it looks: four files per version and a list. [`archive/zip`](https://pkg.go.dev/archive/zip) is all you need for the archive.

To look around by hand:

```bash
go run ./4-engineering/modules/build/cmd/publish DIRECTORY v1.0.0 /tmp/proxy
GOPROXY=file:///tmp/proxy GOSUMDB=off go list -m -versions example.com/text
```
