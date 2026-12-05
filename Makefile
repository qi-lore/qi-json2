# Developer Makefile for qi-json2
#
# The required verification order:
#   test -> gofmt check -> vet -> golangci-lint
# Run everything with `make verify`.

GO            ?= go
GOLANGCI_LINT ?= golangci-lint
PKG           ?= ./...
FUZZ_TIME     ?= 10s
BENCH_TIME    ?= 1s
COVER_PROFILE ?= cover.out

# The shipped module targets Go 1.24 and needs no GOEXPERIMENT. Only the nested
# bench/ module pins the classic encoding/json (v1) semantics: go1.27 enables the
# jsonv2 implementation by default, so `nojsonv2` is applied to the bench target
# alone. Override BENCH_GOEXPERIMENT on the command line to compare against jsonv2.
BENCH_GOEXPERIMENT ?= nojsonv2

.DEFAULT_GOAL := help
.PHONY: help verify test race generate fmt fmt-check vet lint fuzz bench external cover clean

help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

verify: ## Run the required checks in order: test, fmt-check, vet, lint
	@$(MAKE) --no-print-directory test
	@$(MAKE) --no-print-directory fmt-check
	@$(MAKE) --no-print-directory vet
	@$(MAKE) --no-print-directory lint

test: ## Run the test suite (no cache)
	$(GO) test $(PKG) -count=1

race: ## Run the test suite with the race detector
	$(GO) test $(PKG) -race -count=1

generate: ## Regenerate the fixture accessors with the build-time generator
	$(GO) run ./cmd/qi-json2-gen -src cmd/qi-json2-gen/example/model.go -type Item -out cmd/qi-json2-gen/example/item_gen.go
	$(GO) run ./cmd/qi-json2-gen -src cmd/qi-json2-gen/example/model.go -type Model -out cmd/qi-json2-gen/example/model_gen.go
	$(GO) run ./cmd/qi-json2-gen -src cmd/qi-json2-gen/example/model.go -type Fold -out cmd/qi-json2-gen/example/fold_gen.go
	$(GO) run ./cmd/qi-json2-gen -src compat/model.go -type Item -out compat/item_gen.go
	$(GO) run ./cmd/qi-json2-gen -src compat/model.go -type Model -out compat/model_gen.go

fmt: ## Format all Go files in place
	gofmt -w .

fmt-check: ## Fail if any Go file is not gofmt-formatted
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		echo "unformatted Go files:"; \
		echo "$$files"; \
		echo "run 'make fmt' to fix"; \
		exit 1; \
	fi

vet: ## Run go vet
	$(GO) vet $(PKG)

lint: ## Run golangci-lint (v2, default linters)
	@command -v $(GOLANGCI_LINT) >/dev/null || { echo "$(GOLANGCI_LINT) is not installed"; exit 1; }
	$(GOLANGCI_LINT) run

bench: ## Run the nested bench module: parity gate + marshal benchmarks vs encoding/json and mailru/easyjson
	cd bench && GOEXPERIMENT=$(BENCH_GOEXPERIMENT) $(GO) test ./... -bench=. -benchmem -benchtime=$(BENCH_TIME)

external: ## Build and test the external compat module (the public-only generator guard)
	cd compat && $(GO) test ./...

cover: ## Write a coverage profile and print per-function coverage
	$(GO) test $(PKG) -count=1 -coverprofile=$(COVER_PROFILE)
	$(GO) tool cover -func=$(COVER_PROFILE)

clean: ## Remove generated artifacts
	rm -f $(COVER_PROFILE)
