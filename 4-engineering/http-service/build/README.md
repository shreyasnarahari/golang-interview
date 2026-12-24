# Build: a service that behaves when others do not

`GET /quote/{symbol}` returns a price. The price comes from another service, which can be slow, hang, fail or return nonsense. Its clients can be slow as well, too many, or hostile. And now and then, somebody deploys a new version in the middle of it.

The contract is the comment at the top of [`service.go`](service.go): the endpoints, and eight numbered requirements. Everything goes into this file or into others that you add. [`main.go`](main.go) and [`upstream/`](upstream/upstream.go) are given.

```bash
make try U=http-service/build
```

Most tests run the service inside of the test process. Those in `process_test.go` start it as a real program, send it a real `SIGTERM`, and count what happens to the requests.

By hand, with three terminals:

```bash
go run ./4-engineering/http-service/build/cmd/upstream
go run ./4-engineering/http-service/build/cmd/quotes
curl -i localhost:8080/quote/ABC
curl -i localhost:8080/quote/HANG       # also SLOW, FAIL, FLAKY, BAD, HUGE, GONE
curl localhost:8081/metrics
```

**Use what you have built.** Your cache from [`sync-atomics`](../../../2-concurrency/sync-atomics/) collapses equal lookups, and your group from [`lifetimes`](../../../2-concurrency/lifetimes/) brings panics back to the handler. Think about the missing part: the cache knows nothing about the age of an entry.

**The order** that works well: the two handlers without any limits; the upstream client with its time limits; the request log and the metrics; the limit on requests in progress; the shutdown.

**The gate:** all tests pass 20 times in a row under `-race`:

```bash
go run ./tools/grade -mine http-service/build -count 20
```
