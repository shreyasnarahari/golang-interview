# Modules: which code is in the program?

A module is a tree of packages with a `go.mod`, and it is released as a whole. The `go` command has one goal above all others: the same source gives the same program, today, next year, and on another machine. Most rules follow from that.

## Minimal Version Selection

`require example.com/c v1.3.0` does not mean "exactly this one". It means **at least v1.3.0**. The `go` command collects all requirements, from your module and from those that you need, and takes the *highest version that somebody asks for*. It does not take the newest one that exists. **[documented]**

- A new release of a dependency changes nothing for you, until somebody requires it. So there is no lock file: `go.mod` is enough to repeat a build.
- A version that is written in `go.mod` can be raised by somebody else, and never lowered.
- There is one version of each path in a program. If two modules need v1.3.0 and v1.4.0, both get v1.4.0. That is right only if v1.4.0 can do everything that v1.3.0 could.

That last condition is the rule of **import compatibility**: whoever breaks something has to take a new path, `example.com/c/v2`. For the compiler, that is another package, with other types, and a program can use both. **[documented]** This is why the first release that matters is v1.0.0, and why v2 is a lot of work for everybody. The unit [`api-design`](../api-design/NOTES.md) is about avoiding it.

`exclude` and `replace` count only in the main module. In a dependency, they have no effect. So a library with a `replace` in its `go.mod` does not work for others.

## go.sum and the proxy

`go.sum` has a checksum for each module that was used. It is no lock file, because it does not choose anything. It makes sure that `v1.3.0` is the same tomorrow. Commit it. When something is missing or different, the build fails, and does not repair it. **[documented]**

By default, modules come from `proxy.golang.org`, and unknown checksums are compared with `sum.golang.org`. The proxy keeps versions even if their repository disappears. For private modules, set `GOPRIVATE`, or their names are sent there.

A published version cannot be taken back. Somebody has it, and has its checksum. What you can do is **retract** it: release a newer version whose `go.mod` says

```
retract v1.1.0 // Greeting does not contain the name.
```

Then `@latest` skips the bad one, and whoever uses it is told by `go list -m -u` and `go get`, with your reason. Existing builds still work.

## Tools

A `tool` directive in `go.mod` (`go get -tool golang.org/x/tools/cmd/stringer`) gives everybody the same version, with `go tool stringer`. The price: the tool's dependencies are now in your `go.mod`, take part in the selection of versions, and are seen by whoever requires your module. For a small generator, that is fine. For a linter with 300 dependencies, it is not. This repository installs its tools with `go install tool@version` in the [Makefile](../../Makefile) for that reason.

`govulncheck` compares your *code* and not only your `go.mod` with the database of known vulnerabilities, and reports those that your program can reach. Run it regularly, and not only when something changes: new entries come in while your code stays the same.

## Workspaces

`go work init ./app ./lib` creates a `go.work`. All builds in that directory now use your local copies, without a `replace` in any `go.mod`. That is for work on two modules at once.

The danger is that it works *for you*. The `go.mod` of `app` still names a published version of `lib`, which does not have your change. So do not commit `go.work` in general, and let the release build run with `GOWORK=off`.

## Vendoring

`go mod vendor` copies all packages that are needed into `vendor/`, and `go build` then uses them. **[documented]** It pays off if a build must not depend on any network, or if changes of dependencies have to be visible in a review. `go build` checks that the list in `vendor/modules.txt` fits `go.mod`, but **not** whether somebody has changed a file there. `go mod vendor`, followed by a look at the differences, shows it.

## Reproducible builds

With the same version of Go, the same modules and the same flags, the result is the same byte by byte. What gets in the way:

- **the directory,** which is in the program for stack traces. `-trimpath` removes it.
- **cgo,** because the C compiler and the system's libraries take part. `CGO_ENABLED=0`, if you can.
- **the state of the repository,** which is recorded too (`-buildvcs`). Build from a clean checkout.
- your own `-ldflags="-X main.date=..."`. Leave it out: `go version -m PROGRAM` shows the version, the commit and all modules without it.

The `go` line in `go.mod` says which version of Go the module needs at least, and which version of the *language* it is written in. If the installed one is older, the command gets a newer toolchain by itself, unless `GOTOOLCHAIN=local` forbids it. **[documented]**

## What is part of a build

A file is left out if its name ends with `_GOOS`, `_GOARCH` or both, and they do not fit. **[documented]** A `parse_js.go` in your parser is code for WebAssembly, and somebody will spend an hour on "undefined: parseJS". A line `//go:build linux && !race` above the package clause can say more.

`//go:embed` puts files into the program. A directory brings all files in it except those that begin with `.` or `_`. With `static/*`, those directly in `static` are there too, and with `all:static` all of them. **[documented]** Files outside of the module cannot be embedded.

## What you may rely on

**Guaranteed:**

- The versions of a build depend only on the `go.mod` files and not on the time.
- A version whose checksum is in `go.sum` never has other content.
- `replace` and `exclude` in dependencies are ignored.

**True today, but not promised:**

- The bytes of a program across versions of Go.
- How the module cache is organised. Never write into it.

## Read next

- [Go Modules Reference](https://go.dev/ref/mod), above all the sections on MVS and on the proxy protocol
- [Minimal Version Selection](https://research.swtch.com/vgo-mvs) by Russ Cox
- [How to handle breaking changes: v2](https://go.dev/blog/v2-go-modules) and [Perfectly Reproducible, Verified Go Toolchains](https://go.dev/blog/rebuild)
