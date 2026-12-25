# golang-interview — common tasks
#
# Practise
#   make try U=lifetimes/build    grade your work in a unit, a milestone or one part of them
#   make tests U=testing/build    grade the tests that you wrote; HINTS=1 explains survivors
#   make debug U=debug/01         grade your repair of a broken program
#   make predict L=allocation     start a lab: write down what you expect
#   make measure L=allocation     compare your predictions with a measurement
#   make check L=allocation       grade your work on the lab's program
#   make anki                     export the recall questions to anki.tsv
#
# Check the repository
#   make tools      install the pinned linter, vulnerability checker and benchstat in .bin/ (once)
#   make ci         everything that CI runs on a pull request: check-repo and grade
#   make fmt        fail if a file is not formatted with gofmt
#   make vet        go vet
#   make lint       golangci-lint
#   make build      compile every package
#   make tooltest   test the programs in tools/ and the harness of the store
#   make grade      every solution passes its tests, and every known-wrong version fails;
#                   U=2-concurrency for a part
#   make test       only the solutions, without the known-wrong versions (alias: race)
#   make claims     run the tests behind the technical claims, and prove the defects in code-review
#   make mdcheck    run the complete programs embedded in Markdown
#   make labs       compare the answer keys of all labs with a measurement
#   make store-crash  1,000 simulated power losses and 200 real kills; MINE=1 for your own store
#   make vuln       govulncheck
#   make next       run everything with the newest version of Go, including candidates
#   make soak       run every solution 100 times to find flaky tests; U=2-concurrency for a part

.PHONY: try tests debug predict measure check anki tools ci check-repo fmt vet lint build tooltest grade test race claims mdcheck labs store-crash vuln next soak

# Tool versions are pinned here and nowhere else. CI installs them with
# `make tools`. They are not `tool` directives in go.mod, because golangci-lint
# would add several hundred indirect dependencies to a module that has none.
GOLANGCI_LINT_VERSION := v2.16.0
GOVULNCHECK_VERSION   := v1.11.0
BENCHSTAT_VERSION     := v0.0.0-20261209194708-331cfee220ce
TOOLS := $(CURDIR)/.bin

build:
	go build ./...

test race:
	go run ./tools/grade -solutions

grade:
	go run ./tools/grade -min-mutants 4 $(if $(U),-unit $(U))

soak:
	go run ./tools/grade -solutions -count 100 $(if $(U),-unit $(U))

tooltest:
	go test ./tools/... ./5-systems/store/harness/...

# Never from the cache: some of these tests depend on the compiler and runtime.
claims:
	go test -count=1 ./internal/claims/ ./interview/answers/code-review/proof

vet:
	go vet ./...

fmt:
	@bad=$$(gofmt -l . $$(find grading tools -name '*.go.txt')); test -z "$$bad" || { echo "not gofmt-clean:"; echo "$$bad"; exit 1; }

need = $(if $($(1)),,$(error usage: make $@ $(1)=$(2)))

try:
	$(call need,U,lifetimes/build)
	go run ./tools/grade -mine $(U)

tests:
	$(call need,U,testing/build)
	go run ./tools/grade -tests $(U) $(if $(HINTS),-hints)

debug:
	$(call need,U,debug/01)
	go run ./tools/grade -debug $(U)

predict measure check:
	$(call need,L,allocation)
	go run ./tools/lab $@ $(L)

labs:
	go run ./tools/lab verify

store-crash:
	STORE_LOSSES=1000 STORE_KILLS=200 go run ./tools/grade $(if $(MINE),-mine,-solutions -unit) store/m4-failure/evidence -timeout 5m

mdcheck:
	go run ./tools/mdcheck

anki:
	go run ./tools/ankiexport

tools:
	GOBIN=$(TOOLS) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	GOBIN=$(TOOLS) go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	GOBIN=$(TOOLS) go install golang.org/x/perf/cmd/benchstat@$(BENCHSTAT_VERSION)

lint:
	@test -x $(TOOLS)/golangci-lint || { echo "golangci-lint is not installed; run: make tools"; exit 1; }
	$(TOOLS)/golangci-lint run ./...

vuln:
	@test -x $(TOOLS)/govulncheck || { echo "govulncheck is not installed; run: make tools"; exit 1; }
	$(TOOLS)/govulncheck ./...

# The go command downloads the version by itself. Without lint: the pinned linter does not know
# the new version yet.
NEXT ?= $(shell curl -fsSL 'https://go.dev/dl/?mode=json&include=all' | sed -n 's/.*"version": "\(go[^"]*\)".*/\1/p' | sed -n 1p)
next:
	@test -n "$(NEXT)" || { echo "cannot find out the newest version; run: make next NEXT=go1.28rc1"; exit 1; }
	GOTOOLCHAIN=$(NEXT) $(MAKE) vet build tooltest claims mdcheck labs grade store-crash

# CI runs these at the same time, each on a machine of its own, and grade in parts.
ci: check-repo grade store-crash

check-repo: fmt vet lint build tooltest claims mdcheck labs
