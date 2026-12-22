DEFAULT_BENCH_REPORT := bench-report.json
BENCH_REPORT ?= $(DEFAULT_BENCH_REPORT)
BENCH_METRIC ?= median

.PHONY: all
all: test

.PHONY: fmt
fmt:
	go vet ./...
	go fmt ./...

.PHONY: fix
fix: fmt
	go fix ./...

.PHONY: clean
clean:
	rm -f -- coverprofile.out "$(DEFAULT_BENCH_REPORT)"

.PHONY: test
test: fmt
	golangci-lint run ./...
	ginkgo run -cover --label-filter="!benchmark" ./...

.PHONY: benchmark
benchmark:
	ginkgo run --label-filter=benchmark --json-report="$(BENCH_REPORT)" ./internal/controllers ./internal/security
	@$(MAKE) --no-print-directory benchmark-report

.PHONY: benchmark-controllers
benchmark-controllers:
	ginkgo run --label-filter=benchmark --json-report="$(BENCH_REPORT)" ./internal/controllers
	@$(MAKE) --no-print-directory benchmark-report

.PHONY: benchmark-security
benchmark-security:
	ginkgo run --label-filter=benchmark --json-report="$(BENCH_REPORT)" ./internal/security
	@$(MAKE) --no-print-directory benchmark-report

.PHONY: benchmark-report
benchmark-report:
	@go run scripts/bench_report.go -metric="$(BENCH_METRIC)" "$(BENCH_REPORT)"

.PHONY: validate
validate: fix test
