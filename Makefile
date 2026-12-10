BENCH_REPORT ?= bench-report.json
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
	rm -f -- coverprofile.out "$(BENCH_REPORT)"

.PHONY: test
test: fmt
	golangci-lint run ./...
	ginkgo run -cover ./...

.PHONY: benchmark
benchmark:
	ginkgo run --label-filter=benchmark --json-report="$(BENCH_REPORT)" ./internal/controllers
	@$(MAKE) --no-print-directory benchmark-report

.PHONY: benchmark-report
benchmark-report:
	@go run scripts/bench_report.go -metric="$(BENCH_METRIC)" "$(BENCH_REPORT)"

.PHONY: validate
validate: fix test
