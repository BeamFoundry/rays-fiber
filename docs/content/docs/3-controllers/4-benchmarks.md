---
title: "Benchmarks & Overhead"
weight: 4
---

# Benchmarks & Overhead

A common question when using declarative, reflection-discovered controllers is how much runtime overhead the abstraction adds compared to registering handlers directly on a plain `*fiber.App`.

Rays Fiber is designed so that **route discovery and wiring happen once at startup**, leaving minimal or zero overhead on the hot request path:

- **Annotated Factory Methods (`rays-factory`):** Invoked **once at startup** during controller registration. The returned Go function or handler is registered directly with Fiber, so request dispatch involves **zero reflection** and tracks plain Fiber closely across the suite (**`1.00x`** geometric mean on JSON and **`1.02x`** across Fiber/`fasthttp` methods on plain string, though individual plain-string microbenchmark rows show variance up to **`1.41x`** on `expr_nt_err_no` and **`1.37x`** on `http_func`).
- **Annotated Direct Methods (`rays-annotated`):** Because Go methods with a leading anonymous annotation struct parameter cannot be passed directly to Fiber as a `fiber.Handler`, Rays Fiber invokes them through a tightly optimized `reflect.Value.Call` wrapper:
  - `Method.Func`, the controller receiver `reflect.Value`, and the injected anonymous struct value are hoisted once at registration.
  - Per-request argument slices use stack-allocated fixed-size arrays (`[3]reflect.Value`, `[4]reflect.Value`, `[5]reflect.Value`).
  - Interface arguments (`fiber.Ctx`, `fiber.Req`, `fiber.Res`, `http.ResponseWriter`) preserve their exact interface `reflect.Type` via `reflect.ValueOf(&arg).Elem()`, avoiding per-request interface-implementation scans.
  - Nil error returns short-circuit before interface boxing.

Dispatch overhead for annotated direct methods is **signature- and workload-specific** — it depends on argument count, return type, and handler adaptor (for example, ~107–291 ns on plain string and ~124–236 ns on simple JSON across Fiber/`fasthttp` signatures, and larger in absolute terms on `http_func` due to `net/http` adaptation). For annotated factory methods, request-time reflection is eliminated, yielding near-parity with plain Fiber on average (with per-method plain-string medians ranging up to `1.41x` for `expr_nt_err_no`, and JSON medians within `0.97x`–`1.04x`).

## Putting the Overhead in Perspective (Canonical `fiber.Ctx` Example)

Using the **canonical `fiber.Ctx` handler** as a reference — where annotated direct dispatch adds approximately **180 ns** (+181 ns on plain string, +171 ns on simple JSON) while the factory variant matches plain Fiber (+0 ns plain string, +2 ns JSON) — the relative impact depends on how much work the handler does:

| Workload (`canonical`) | Baseline Latency | Annotated Direct Overhead (~180 ns) | Annotated Factory Overhead |
| :--- | ---: | ---: | ---: |
| Static `"Hello, World!"` string | ~110 ns | ~2.65x (+181 ns) | **1.00x** (+0 ns) |
| Minimal JSON (`{"message":"hello","status":200}`) | ~320 ns | ~1.53x (+171 ns) | **1.01x** (+2 ns) |
| Typical API endpoint (1 ms DB / service work) | 1,000,000 ns | **~0.02%** (+180 ns) | **~0.00%** |

Other signatures have different absolute dispatch costs (see the full tables below), but the same trade-off applies in practice:
- For typical HTTP APIs doing JSON decoding, authentication, database queries, or downstream calls, **annotated direct methods** add negligible overhead compared to millisecond-scale I/O.
- For ultra-low-latency, microsecond-scale endpoints (health checks, in-memory caches, high-QPS proxies), switching a controller method to an **annotated factory method** avoids request-time reflection while keeping full declarative `RequestMapping`, middleware, and filter support.

## Benchmark Methodology

The benchmark suite in [`internal/controllers/controller_benchmark_test.go`](https://github.com/BeamFoundry/rays-fiber/blob/main/internal/controllers/controller_benchmark_test.go) uses Ginkgo and `gomega/gmeasure` to compare every supported handler signature across:

- **`fiber`**: Plain `fiber.New(...)` with `app.Group("/bench")` route registration.
- **`rays-factory`**: `FiberController` using annotated factory methods.
- **`rays-annotated`**: `FiberController` using annotated direct methods.

To isolate **method-dispatch overhead** fairly:
- Each implementation runs in its own `*fiber.App` with identical `/bench/<method>` paths, identical route count (18 routes), identical `fiber.Config`, and equivalent transaction-context binding middleware.
- Each route case runs an initial functional assertion (`200 OK` and exact body match) and **50 warmup requests**, followed by **1,000 measured samples** of **250 requests per sample** (250,000 measured requests per route case).
- Two response workloads are tested:
  1. **Plain String Response:** `"Hello, World!"`
  2. **Simple JSON Response:** `{"message":"hello","status":200}`

### Test Environment

- **CPU:** 13th Gen Intel Core i9-13900HX (32 CPUs, `x86_64`)
- **Go:** `go1.27.2 linux/amd64`
- **Fiber:** `github.com/gofiber/fiber/v3 v3.7.0`
- **fasthttp:** `github.com/valyala/fasthttp v1.81.0`
- **Metric shown:** Median of the 1,000 per-request batch averages

---

## Benchmark Report

### 1. Plain String Response (`"Hello, World!"`)

| Method | `fiber` | `rays-factory` (vs `fiber`) | `rays-annotated` (vs `fiber`) | `annotated / factory` |
| :--- | ---: | ---: | ---: | ---: |
| `canonical` | 110ns | 110ns (1.00x) | 291ns (2.65x) | 2.65x |
| `canonical_void` | 126ns | 118ns (0.94x) | 263ns (2.09x) | 2.23x |
| `expr` | 125ns | 125ns (1.00x) | 332ns (2.66x) | 2.66x |
| `expr_void` | 125ns | 127ns (1.02x) | 296ns (2.37x) | 2.33x |
| `expr_nt` | 151ns | 152ns (1.01x) | 375ns (2.48x) | 2.47x |
| `expr_nt_void` | 153ns | 158ns (1.03x) | 444ns (2.90x) | 2.81x |
| `expr_nt_no` | 155ns | 154ns (0.99x) | 376ns (2.43x) | 2.44x |
| `expr_nt_no_void` | 157ns | 157ns (1.00x) | 341ns (2.17x) | 2.17x |
| `expr_nt_err` | 167ns | 153ns (0.92x) | 377ns (2.26x) | 2.46x |
| `expr_nt_err_void` | 151ns | 176ns (1.17x) | 325ns (2.15x) | 1.85x |
| `expr_nt_err_no` | 158ns | 222ns (1.41x) | 366ns (2.32x) | 1.65x |
| `expr_nt_err_no_void` | 153ns | 150ns (0.98x) | 400ns (2.61x) | 2.67x |
| `http_handler_func` | 3.03µs | 3.07µs (1.01x) | — | — |
| `http_handler` | 4.03µs | 3.41µs (0.85x) | — | — |
| `http_func` | 2.86µs | 3.92µs (1.37x) | 5.73µs (2.00x) | 1.46x |
| `fasthttp` | 142ns | 128ns (0.90x) | 249ns (1.75x) | 1.95x |
| `fasthttp_err` | 130ns | 129ns (0.99x) | 287ns (2.21x) | 2.22x |
| `fasthttp_handler` | 142ns *(fasthttp baseline)* | 131ns (0.92x) | — | — |

**Summary (geometric mean overhead vs. plain `fiber`, common methods):**
- **`rays-factory`:** `1.04x` (all methods) | **`1.02x`** (Fiber / `fasthttp` methods)
- **`rays-annotated`:** `2.32x` (all methods) | **`2.34x`** (Fiber / `fasthttp` methods)
- **`annotated / factory`** (Fiber / `fasthttp` methods): **`2.30x`**

---

### 2. Simple JSON Response (`{"message":"hello","status":200}`)

| Method | `fiber` | `rays-factory` (vs `fiber`) | `rays-annotated` (vs `fiber`) | `annotated / factory` |
| :--- | ---: | ---: | ---: | ---: |
| `canonical` | 320ns | 322ns (1.01x) | 491ns (1.53x) | 1.52x |
| `canonical_void` | 318ns | 317ns (1.00x) | 467ns (1.47x) | 1.47x |
| `expr` | 317ns | 316ns (1.00x) | 537ns (1.69x) | 1.70x |
| `expr_void` | 324ns | 333ns (1.03x) | 496ns (1.53x) | 1.49x |
| `expr_nt` | 347ns | 352ns (1.01x) | 569ns (1.64x) | 1.62x |
| `expr_nt_void` | 354ns | 356ns (1.01x) | 542ns (1.53x) | 1.52x |
| `expr_nt_no` | 351ns | 349ns (0.99x) | 587ns (1.67x) | 1.68x |
| `expr_nt_no_void` | 356ns | 357ns (1.00x) | 538ns (1.51x) | 1.51x |
| `expr_nt_err` | 351ns | 347ns (0.99x) | 577ns (1.64x) | 1.66x |
| `expr_nt_err_void` | 353ns | 347ns (0.98x) | 535ns (1.52x) | 1.54x |
| `expr_nt_err_no` | 353ns | 367ns (1.04x) | 571ns (1.62x) | 1.56x |
| `expr_nt_err_no_void` | 360ns | 356ns (0.99x) | 541ns (1.50x) | 1.52x |
| `http_handler_func` | 2.93µs | 3.01µs (1.03x) | — | — |
| `http_handler` | 3.46µs | 3.35µs (0.97x) | — | — |
| `http_func` | 3.05µs | 3.02µs (0.99x) | 4.40µs (1.44x) | 1.46x |
| `fasthttp` | 339ns | 331ns (0.98x) | 463ns (1.37x) | 1.40x |
| `fasthttp_err` | 333ns | 339ns (1.02x) | 497ns (1.49x) | 1.47x |
| `fasthttp_handler` | 339ns *(fasthttp baseline)* | 336ns (0.99x) | — | — |

**Summary (geometric mean overhead vs. plain `fiber`, common methods):**
- **`rays-factory`:** **`1.00x`** (all methods) | **`1.00x`** (Fiber / `fasthttp` methods)
- **`rays-annotated`:** `1.54x` (all methods) | **`1.55x`** (Fiber / `fasthttp` methods)
- **`annotated / factory`** (Fiber / `fasthttp` methods): **`1.54x`**

### Notes on Specific Rows

- **`http_handler_func`, `http_handler`, and `fasthttp_handler`** do not have annotated direct equivalents (`—`) because those signatures return handler values (`http.HandlerFunc`, `http.Handler`, `fasthttp.RequestHandler`) and are inherently factory-style methods.
- **`net/http` handlers (`http_*`)** take ~3 µs across all implementations (including plain Fiber) because Fiber must convert each `fasthttp.RequestCtx` to `http.ResponseWriter` / `*http.Request` via its `net/http` adaptor.

## Running the Benchmarks Yourself

You can reproduce this report locally using the repository's `Makefile` targets:

```bash
# Run the 1,000-sample benchmark suite and print the median summary table
make benchmark

# Inspect alternative statistics (median, mean, min, or max) from the saved report
BENCH_METRIC=mean make benchmark-report
BENCH_METRIC=min  make benchmark-report

# Remove the generated bench-report.json file
make clean
```
