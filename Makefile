# golang-interview — common tasks
#
# make build          compile all packages
# make test           run the reference solution tests (green)
# make race           solution tests under the race detector
# make vet            go vet all packages
# make fmt            fail if any file is not gofmt-clean
# make exercise T=06  run module 06's exercise tests (red until you implement the stubs)
# make capstone C=rate-limiter  run a capstone's acceptance tests (red until implemented)
# make mdcheck        compile-check complete Go programs embedded in markdown
# make anki           export question banks to anki.tsv (Anki-importable deck)
# make tools          install the pinned linter and vulnerability checker in .bin/
# make lint           golangci-lint
# make vuln           govulncheck
# make ci             everything CI runs

.PHONY: build test race vet fmt exercise capstone mdcheck anki tools lint vuln ci

# Tool versions are pinned here and nowhere else. CI installs them with
# `make tools`. They are not `tool` directives in go.mod, because golangci-lint
# would add several hundred indirect dependencies to a module that has none.
GOLANGCI_LINT_VERSION := v2.16.0
GOVULNCHECK_VERSION   := v1.11.0
TOOLS := $(CURDIR)/.bin

build:
	go build ./...

test:
	go test ./core-topics/*/solutions/ ./capstones/*/solution/

race:
	go test -race -count=3 ./core-topics/*/solutions/ ./capstones/*/solution/

vet:
	go vet ./...

fmt:
	@test -z "$$(gofmt -l .)" || (echo "not gofmt-clean:"; gofmt -l .; exit 1)

exercise:
	@if [ -z "$(T)" ]; then echo "usage: make exercise T=06"; exit 1; fi
	go test -v ./core-topics/$(T)-*/exercises/

capstone:
	@if [ -z "$(C)" ]; then echo "usage: make capstone C=rate-limiter"; exit 1; fi
	go test -v ./capstones/$(C)/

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

ci: fmt vet build test mdcheck
