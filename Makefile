# golang-interview — common tasks
#
# make build          compile all packages
# make test           check every reference solution (always with -race)
# make race           the same as make test
# make grade          check every solution, and that known-wrong versions fail
# make vet            go vet all packages
# make fmt            fail if any file is not gofmt-clean
# make exercise T=06  grade your own code in module 06: PASS, FAIL or TODO per test
# make capstone C=rate-limiter  grade your own code in a capstone
# make labs           build every lab, run those that end by themselves, check answers
# make mdcheck        compile-check complete Go programs embedded in markdown
# make anki           export question banks to anki.tsv (Anki-importable deck)
# make tools          install the pinned linter and vulnerability checker in .bin/
# make lint           golangci-lint
# make vuln           govulncheck
# make ci             everything CI runs

.PHONY: build test race grade vet fmt exercise capstone labs mdcheck anki tools lint vuln ci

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

ci: fmt vet lint build test mdcheck
