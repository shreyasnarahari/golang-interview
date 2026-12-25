# Quiz: the reasons

**`diamond`: v1.4.0.** The highest that somebody requires, and not the highest that exists.

**`direct-lower`: v1.3.0.** Your line says "at least v1.2.0", and A says "at least v1.3.0". `go mod tidy` corrects the line.

**`needed-by-nobody`: v1.4.0.** A v1.2.0 is built, and does not need C. But B's requirement of C counts, although it is there only because of the old A. C is in the list and not in the program, because no package imports it.

**`excluded`: v1.3.0.** Since Go 1.16, a requirement of an excluded version is ignored. B was not asked whether it can live with v1.3.0, so test that. Before Go 1.16, it was replaced by the next higher version.

**`retracted`: v1.4.0.** `@latest` skips it. `go get C@v1.5.0` would still work, with a warning. Here the version retracts itself, which looks strange and is allowed: a release that was published by accident.

**`two-majors`: yes.** They have different paths, so they are different packages. A value of a type from one is not a value of the other.

**`replace-below`: no.** Only the main module may replace something. Otherwise each dependency could decide what is in your program.

**`workspace`: no, `workspace-on`: yes.** This is how "works on my machine" happens. The release build has to run with `GOWORK=off`.

**`vendor-change`: no.** Only the list of modules is compared. A change in `vendor/` is a change of the program that no checksum notices. In a review, look at `git diff vendor/` too.

**`missing-sum`: no.** `go build` fails and names the command that would repair it. It does not change `go.mod` or `go.sum` by itself, so that a build in CI never uses something that nobody has committed. `go get` and `go mod tidy` do.

**`trimpath`: no, `trimpath-on`: yes.** Without the flag, the directory is in the program, for the stack traces.

**`embed-hidden`: no, `embed-star`: yes.** The directory leaves out names with `.` and `_`. The star matches them, because it names them itself. If you mean everything, `all:static` says so.

**`file-name`: no.** `js` is a `GOOS`. So are `windows`, `linux`, `android` and `ios`, and `arm` and `wasm` are values of `GOARCH`. `_test.go` belongs to the same family.
