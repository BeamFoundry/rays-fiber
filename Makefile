SHELL := /usr/bin/env bash
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help
.NOTPARALLEL:
unexport CDPATH

GO                   ?= go
GOLANGCI_LINT        ?= golangci-lint
GOLANGCI_CONFIG      ?= $(ROOT_DIR)/.golangci.yml
GINKGO               ?= $(GO) run github.com/onsi/ginkgo/v2/ginkgo
GINKGO_FLAGS         ?= --race --covermode=atomic
GOVULNCHECK_VERSION  ?= v1.11.0
GOVULNCHECK          ?= $(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
COVERPROFILE         ?= coverprofile.out
GOWORK_STANDALONE    ?= off
DEFAULT_BENCH_REPORT := bench-report.json
BENCH_REPORT         ?= $(DEFAULT_BENCH_REPORT)
BENCH_METRIC         ?= median

UNIT_SUBMODULES := \
	pkg/middleware/contrib/otel \
	pkg/storage/drivers/sqlite3

DOCKER_SUBMODULES := \
	pkg/storage/drivers/aerospike \
	pkg/storage/drivers/couchbase \
	pkg/storage/drivers/etcd \
	pkg/storage/drivers/memcache \
	pkg/storage/drivers/mongodb \
	pkg/storage/drivers/mysql \
	pkg/storage/drivers/postgres \
	pkg/storage/drivers/redis \
	pkg/storage/drivers/rueidis \
	pkg/storage/drivers/valkey

SUBMODULES := $(UNIT_SUBMODULES) $(DOCKER_SUBMODULES)

# Upstream github.com/gofiber/storage/mysql/v2 requires an untagged
# test-only module (github.com/gofiber/storage/testhelpers/tck v1.0.0) via a
# local replace directive, so `go mod tidy` needs `-e` for this submodule.
TIDY_E_SUBMODULES := pkg/storage/drivers/mysql

comma := ,
empty :=
space := $(empty) $(empty)
ROOT_SKIP_PACKAGES := $(subst $(space),$(comma),$(strip $(SUBMODULES)))

MAKE_CMD := $(MAKE)
ROOT_DIR := $(CURDIR)

##@ General

.PHONY: help
help: ## Display this categorized help message
	@awk 'BEGIN {FS = ":.*## "; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} \
		/^[a-zA-Z0-9_-]+:.*## / { printf "  \033[36m%-21s\033[0m %s\n", $$1, $$2 } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)

.PHONY: all
all: check ## Run the full read-only verification suite (alias for check)

.PHONY: validate
validate: pre-commit vet mod-check lint ## Apply pre-commit fixes/formatting, then run vet, mod-check, lint, and silent test (skips redundant fmt-check/fix-check)
	@out=$$(mktemp); trap 'rm -f -- "$$out"' EXIT; \
	status=0; \
	$(MAKE_CMD) --no-print-directory test >"$$out" 2>&1 || status=$$?; \
	if [ "$$status" -ne 0 ]; then \
		cat -- "$$out"; \
		exit "$$status"; \
	fi

.PHONY: clean
clean: ## Remove generated test, coverage, and benchmark artifacts
	rm -f -- "$(COVERPROFILE)" coverage.txt "$(DEFAULT_BENCH_REPORT)"
	@cov_dir=$$(dirname -- "$(COVERPROFILE)"); \
	cov_file=$$(basename -- "$(COVERPROFILE)"); \
	for mod in $(SUBMODULES); do \
		rm -f -- "$$mod/coverage.txt"; \
		if [[ "$(COVERPROFILE)" == */* ]]; then \
			slug="$${mod//\//_}"; \
			rm -f -- "$${cov_dir%/}/$${slug}-$${cov_file}"; \
		else \
			rm -f -- "$$mod/$(COVERPROFILE)"; \
		fi; \
	done

##@ Pre-commit (Mutating)

.PHONY: fix
fix: ## Apply Go automated fixes and modernizers (go fix)
	$(GO) fix ./...
	@for mod in $(SUBMODULES); do \
		(cd "$$mod" && $(GO) fix ./...); \
	done

.PHONY: fmt
fmt: ## Format Go files using .golangci.yml formatters (gofmt, gofumpt, goimports)
	$(GOLANGCI_LINT) fmt ./...
	@for mod in $(SUBMODULES); do \
		(cd "$$mod" && $(GOLANGCI_LINT) fmt --config "$(GOLANGCI_CONFIG)" ./...); \
	done

.PHONY: tidy
tidy: ## Tidy Go module dependencies (go.mod / go.sum)
	$(GO) mod tidy
	@for mod in $(SUBMODULES); do \
		tidy_flags=(); \
		if [[ " $(TIDY_E_SUBMODULES) " == *" $$mod "* ]]; then \
			tidy_flags=(-e); \
		fi; \
		(cd "$$mod" && $(GO) mod tidy "$${tidy_flags[@]}"); \
	done

.PHONY: pre-commit
pre-commit: fix fmt ## Run source-mutating pre-commit tasks in order (fix, then fmt)

##@ Quality Gates (Read-Only)

.PHONY: vet
vet: ## Run Go static analysis (go vet)
	$(GO) vet ./...
	@for mod in $(SUBMODULES); do \
		(cd "$$mod" && $(GO) vet ./...); \
	done

.PHONY: fmt-check
fmt-check: ## Verify formatting matches .golangci.yml without modifying files
	$(GOLANGCI_LINT) fmt --diff ./...
	@for mod in $(SUBMODULES); do \
		(cd "$$mod" && $(GOLANGCI_LINT) fmt --config "$(GOLANGCI_CONFIG)" --diff ./...); \
	done

.PHONY: fix-check
fix-check: ## Verify no pending go fix rewrites exist without modifying files
	$(GO) fix -diff ./...
	@for mod in $(SUBMODULES); do \
		(cd "$$mod" && $(GO) fix -diff ./...); \
	done

.PHONY: mod-check
mod-check: ## Verify module checksums and go.mod/go.sum tidiness without modifying files
	GOWORK=$(GOWORK_STANDALONE) $(GO) mod verify
	GOWORK=$(GOWORK_STANDALONE) $(GO) mod tidy -diff
	@for mod in $(SUBMODULES); do \
		tidy_flags=(); \
		if [[ " $(TIDY_E_SUBMODULES) " == *" $$mod "* ]]; then \
			tidy_flags=(-e); \
		fi; \
		(cd "$$mod" && GOWORK=$(GOWORK_STANDALONE) $(GO) mod verify && GOWORK=$(GOWORK_STANDALONE) $(GO) mod tidy "$${tidy_flags[@]}" -diff); \
	done

.PHONY: lint
lint: ## Run golangci-lint linters configured in .golangci.yml
	$(GOLANGCI_LINT) run ./...
	@for mod in $(SUBMODULES); do \
		(cd "$$mod" && $(GOLANGCI_LINT) run --config "$(GOLANGCI_CONFIG)" ./...); \
	done

.PHONY: test
test: ## Run root and non-Docker submodule Ginkgo suites with race detector and exact 100% statement coverage
	@cov_dir=$$(dirname -- "$(COVERPROFILE)"); \
	cov_file=$$(basename -- "$(COVERPROFILE)"); \
	mkdir -p -- "$$cov_dir"; \
	abs_cov_dir=$$(CDPATH= cd -- "$$cov_dir" && pwd); \
	rm -f -- "$(COVERPROFILE)"; \
	$(GINKGO) run $(GINKGO_FLAGS) --skip-package="$(ROOT_SKIP_PACKAGES)" --output-dir="$$abs_cov_dir" --coverprofile="$$cov_file" ./...; \
	test -f "$(COVERPROFILE)" || { echo "Error: $(COVERPROFILE) was not generated" >&2; exit 1; }; \
	awk -f "$(ROOT_DIR)/scripts/check-coverage.awk" "$(COVERPROFILE)" >&2; \
	for mod in $(UNIT_SUBMODULES); do \
		if [[ "$(COVERPROFILE)" == */* ]]; then \
			slug="$${mod//\//_}"; \
			mod_out_dir="$$abs_cov_dir"; \
			mod_cov_file="$${slug}-$${cov_file}"; \
			mod_cov="$${abs_cov_dir%/}/$${mod_cov_file}"; \
		else \
			mod_out_dir="."; \
			mod_cov_file="$$cov_file"; \
			mod_cov="$$mod/$$cov_file"; \
		fi; \
		rm -f -- "$$mod_cov"; \
		(cd "$$mod" && $(GINKGO) run $(GINKGO_FLAGS) --output-dir="$$mod_out_dir" --coverprofile="$$mod_cov_file" ./...); \
		test -f "$$mod_cov" || { echo "Error: $$mod_cov was not generated" >&2; exit 1; }; \
		awk -f "$(ROOT_DIR)/scripts/check-coverage.awk" "$$mod_cov" >&2; \
	done

.PHONY: test-drivers
test-drivers: ## Run Docker/testcontainers storage driver suites with race detector and exact 100% statement coverage (requires Docker)
	@cov_dir=$$(dirname -- "$(COVERPROFILE)"); \
	cov_file=$$(basename -- "$(COVERPROFILE)"); \
	mkdir -p -- "$$cov_dir"; \
	abs_cov_dir=$$(CDPATH= cd -- "$$cov_dir" && pwd); \
	for mod in $(DOCKER_SUBMODULES); do \
		if [[ "$(COVERPROFILE)" == */* ]]; then \
			slug="$${mod//\//_}"; \
			mod_out_dir="$$abs_cov_dir"; \
			mod_cov_file="$${slug}-$${cov_file}"; \
			mod_cov="$${abs_cov_dir%/}/$${mod_cov_file}"; \
		else \
			mod_out_dir="."; \
			mod_cov_file="$$cov_file"; \
			mod_cov="$$mod/$$cov_file"; \
		fi; \
		rm -f -- "$$mod_cov"; \
		(cd "$$mod" && $(GINKGO) run $(GINKGO_FLAGS) --output-dir="$$mod_out_dir" --coverprofile="$$mod_cov_file" ./...); \
		test -f "$$mod_cov" || { echo "Error: $$mod_cov was not generated" >&2; exit 1; }; \
		awk -f "$(ROOT_DIR)/scripts/check-coverage.awk" "$$mod_cov" >&2; \
	done

.PHONY: build-check
build-check: ## Cross-compile (linux/darwin/windows, CGO_ENABLED=0) and compile tests/benchmarks across root and submodules
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOWORK=$(GOWORK_STANDALONE) $(GO) build ./...
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 GOWORK=$(GOWORK_STANDALONE) $(GO) build ./...
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOWORK=$(GOWORK_STANDALONE) $(GO) build ./...
	GOWORK=$(GOWORK_STANDALONE) $(GO) test -tags=benchmark -run='^$$' ./...
	@for mod in $(SUBMODULES); do \
		(cd "$$mod" && \
			GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOWORK=$(GOWORK_STANDALONE) $(GO) build ./... && \
			GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 GOWORK=$(GOWORK_STANDALONE) $(GO) build ./... && \
			GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOWORK=$(GOWORK_STANDALONE) $(GO) build ./... && \
			GOWORK=$(GOWORK_STANDALONE) $(GO) test -tags=benchmark -run='^$$' ./...); \
	done

.PHONY: vulncheck
vulncheck: ## Scan for reachable vulnerabilities with govulncheck (requires network)
	GOWORK=$(GOWORK_STANDALONE) $(GOVULNCHECK) ./...
	@for mod in $(SUBMODULES); do \
		(cd "$$mod" && GOWORK=$(GOWORK_STANDALONE) $(GOVULNCHECK) ./...); \
	done

.PHONY: check
check: vet fmt-check fix-check mod-check lint test ## Run all offline read-only quality gates (CI / code-rejection suite)

##@ Release Preflight (Read-Only)

.PHONY: prerelease
prerelease: ## Preflight checks before cutting an RC on next (branch sync, go.mod drift, gates, build, vulncheck)
	@MAKE_BIN="$(MAKE_CMD)" GO="$(GO)" ./scripts/release-preflight.sh prerelease

.PHONY: release
release: ## Preflight checks before cutting a stable release on main (branch state, go.mod dev-version check, gates, build, vulncheck)
	@MAKE_BIN="$(MAKE_CMD)" GO="$(GO)" ./scripts/release-preflight.sh release

##@ Release Promotion (Mutating)

.PHONY: prepare-release
prepare-release: ## Create a branch from next rebased linearly onto main (RELEASE_BRANCH, DROP_NEXT_RELEASES=1, RUN_CHECKS=1)
	@MAKE_BIN="$(MAKE_CMD)" GO="$(GO)" ./scripts/prepare-release.sh

##@ Informative (Non-Gating)

.PHONY: benchmark
benchmark: ## Run controller and security Ginkgo/gmeasure benchmarks and print report
	$(GINKGO) run --tags=benchmark --label-filter=benchmark --json-report="$(BENCH_REPORT)" ./internal/controllers ./internal/security
	@$(MAKE_CMD) --no-print-directory benchmark-report

.PHONY: benchmark-controllers
benchmark-controllers: ## Run controller Ginkgo/gmeasure benchmarks and print report
	$(GINKGO) run --tags=benchmark --label-filter=benchmark --json-report="$(BENCH_REPORT)" ./internal/controllers
	@$(MAKE_CMD) --no-print-directory benchmark-report

.PHONY: benchmark-security
benchmark-security: ## Run security Ginkgo/gmeasure benchmarks and print report
	$(GINKGO) run --tags=benchmark --label-filter=benchmark --json-report="$(BENCH_REPORT)" ./internal/security
	@$(MAKE_CMD) --no-print-directory benchmark-report

.PHONY: benchmark-report
benchmark-report: ## Render tables from saved benchmark JSON report (BENCH_METRIC=median|mean|min|max)
	@$(GO) run scripts/bench_report.go -metric="$(BENCH_METRIC)" "$(BENCH_REPORT)"

.PHONY: coverage
coverage: ## Display per-function and total coverage report for root and non-Docker submodules (regenerates if stale)
	@cov_dir=$$(dirname -- "$(COVERPROFILE)"); \
	cov_file=$$(basename -- "$(COVERPROFILE)"); \
	prune_args=(-path './.git' -prune -o -path './docs' -prune -o); \
	for mod in $(SUBMODULES); do \
		prune_args+=(-path "./$$mod" -prune -o); \
	done; \
	if [ ! -f "$(COVERPROFILE)" ] || [ -n "$$(find . "$${prune_args[@]}" -type f \( -name '*.go' -o -name 'go.mod' -o -name 'go.sum' \) -newer "$(COVERPROFILE)" -print -quit)" ]; then \
		echo "Generating fresh $(COVERPROFILE)..." >&2; \
		mkdir -p -- "$$cov_dir"; \
		abs_cov_dir=$$(CDPATH= cd -- "$$cov_dir" && pwd); \
		rm -f -- "$(COVERPROFILE)"; \
		$(GINKGO) run --skip-package="$(ROOT_SKIP_PACKAGES)" --output-dir="$$abs_cov_dir" --coverprofile="$$cov_file" ./...; \
	fi
	$(GO) tool cover -func="$(COVERPROFILE)"
	@cov_dir=$$(dirname -- "$(COVERPROFILE)"); \
	cov_file=$$(basename -- "$(COVERPROFILE)"); \
	for mod in $(UNIT_SUBMODULES); do \
		if [[ "$(COVERPROFILE)" == */* ]]; then \
			mkdir -p -- "$$cov_dir"; \
			abs_cov_dir=$$(CDPATH= cd -- "$$cov_dir" && pwd); \
			slug="$${mod//\//_}"; \
			mod_out_dir="$$abs_cov_dir"; \
			mod_cov_file="$${slug}-$${cov_file}"; \
			mod_cov="$${abs_cov_dir%/}/$${mod_cov_file}"; \
			mod_cov_arg="$$mod_cov"; \
		else \
			mod_out_dir="."; \
			mod_cov_file="$$cov_file"; \
			mod_cov="$$mod/$$cov_file"; \
			mod_cov_arg="$$cov_file"; \
		fi; \
		if [ ! -f "$$mod_cov" ] || [ -n "$$(find "$$mod" -type f \( -name '*.go' -o -name 'go.mod' -o -name 'go.sum' \) -newer "$$mod_cov" -print -quit)" ]; then \
			echo "Generating fresh $$mod_cov..." >&2; \
			rm -f -- "$$mod_cov"; \
			(cd "$$mod" && $(GINKGO) run --output-dir="$$mod_out_dir" --coverprofile="$$mod_cov_file" ./...); \
		fi; \
		echo "" && echo "=== $$mod ==="; \
		(cd "$$mod" && $(GO) tool cover -func="$$mod_cov_arg"); \
	done

.PHONY: deps-outdated
deps-outdated: ## List direct go.mod dependencies with newer versions available across root and submodules
	@GOWORK=$(GOWORK_STANDALONE) $(GO) list -m -u -f '{{if and (not .Main) (not .Indirect) .Update}}{{.Path}}: {{.Version}} -> {{.Update.Version}}{{end}}' all
	@for mod in $(SUBMODULES); do \
		out=$$(cd "$$mod" && GOWORK=$(GOWORK_STANDALONE) $(GO) list -m -u -f '{{if and (not .Main) (not .Indirect) .Update}}{{.Path}}: {{.Version}} -> {{.Update.Version}}{{end}}' all); \
		if [ -n "$$out" ]; then \
			printf '%s\n' "$$out" | sed "s|^|[$$mod] |"; \
		fi; \
	done
