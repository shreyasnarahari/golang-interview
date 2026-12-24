# golang-interview — common tasks
#
# Practise
#   make exercise T=06            grade your code in module 06: PASS, FAIL or TODO per test
#   make capstone C=rate-limiter  grade your code in a capstone
#   make anki                     export the question banks to anki.tsv
#
# Check the repository
#   make tools      install the pinned linter and vulnerability checker in .bin/ (once)
#   make ci         everything that CI runs on a pull request
#   make fmt        fail if a file is not formatted with gofmt
#   make vet        go vet
#   make lint       golangci-lint
#   make build      compile every package
#   make tooltest   test the programs in tools/
#   make grade      every solution passes its tests, and every known-wrong version fails
#   make test       only the solutions, without the known-wrong versions (alias: race)
#   make claims     run the tests behind the technical claims in the notes
#   make mdcheck    run the complete programs embedded in Markdown
#   make labs       build every lab, run those that end by themselves, check answers
#   make vuln       govulncheck
#   make soak       run every solution 100 times to find flaky tests (several minutes)

.PHONY: exercise capstone anki tools ci fmt vet lint build tooltest grade test race claims mdcheck labs vuln soak

# Tool versions are pinned here and nowhere else. CI installs them with
# `make tools`. They are not `tool` directives in go.mod, because golangci-lint
# would add several hundred indirect dependencies to a module that has none.
GOLANGCI_LINT_VERSION := v2.16.0
GOVULNCHECK_VERSION   := v1.11.0
TOOLS := $(CURDIR)/.bin

build:
	go build ./...

test race:
	go run ./tools/grade -solutions

grade:
	go run ./tools/grade

soak:
	go run ./tools/grade -solutions -count 100

tooltest:
	go test ./tools/...

# Never from the cache: some of these tests depend on the compiler and runtime.
claims:
	go test -count=1 ./internal/claims/

vet:
	go vet ./...

fmt:
	@test -z "$$(gofmt -l .)" || (echo "not gofmt-clean:"; gofmt -l .; exit 1)

exercise:
	@if [ -z "$(T)" ]; then echo "usage: make exercise T=06"; exit 1; fi
	go run ./tools/grade -mine $(T)

capstone:
	@if [ -z "$(C)" ]; then echo "usage: make capstone C=rate-limiter"; exit 1; fi
	go run ./tools/grade -mine $(C)

# Labs that serve until interrupted. They are built but not run.
SERVER_LABS := pprofserver

labs:
	@set -e; dir=$$(mktemp -d); trap 'rm -rf "$$dir"' EXIT; \
	for main in core-topics/*/lab/*/main.go; do \
		lab=$$(dirname $$main); name=$$(basename $$lab); \
		go build -o $$dir/$$name ./$$lab; \
		case " $(SERVER_LABS) " in *" $$name "*) echo "built $$name"; continue;; esac; \
		status=0; timeout 60 $$dir/$$name >$$dir/out 2>&1 || status=$$?; \
		if [ $$status -ne 0 ]; then \
			tail -20 $$dir/out; \
			echo "lab $$name failed with status $$status (124 means that it did not end)"; exit 1; \
		fi; \
		echo "built and ran $$name"; \
	done
	go test $$(go list ./... | grep /lab/)

mdcheck:
	go run ./tools/mdcheck

anki:
	go run ./tools/ankiexport

tools:
	GOBIN=$(TOOLS) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	GOBIN=$(TOOLS) go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

lint:
	@test -x $(TOOLS)/golangci-lint || { echo "golangci-lint is not installed; run: make tools"; exit 1; }
	$(TOOLS)/golangci-lint run ./...

vuln:
	@test -x $(TOOLS)/govulncheck || { echo "govulncheck is not installed; run: make tools"; exit 1; }
	$(TOOLS)/govulncheck ./...

ci: fmt vet lint build tooltest grade claims mdcheck labs
