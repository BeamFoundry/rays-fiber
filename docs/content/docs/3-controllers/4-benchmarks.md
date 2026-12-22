---
title: "Benchmarks & Overhead"
weight: 4
---

# Benchmarks & Overhead

A common question when using declarative, reflection-discovered controllers is how much runtime overhead the abstraction adds compared to registering handlers directly on a plain `*fiber.App` — both with and without `rays-web-security`.

Rays Fiber is designed so that **route discovery and wiring happen once at startup**, leaving minimal or zero overhead on the hot request path:

- **Annotated Factory Methods (`rays-factory`):** Invoked **once at startup** during controller registration. The returned Go function or handler is registered directly with Fiber, so request dispatch involves **zero reflection** and matches plain Fiber across the suite (**`0.97x`** geometric mean on plain string and **`0.99x`** on simple JSON).
- **Annotated Direct Methods (`rays-annotated`):** Because Go methods with a leading anonymous annotation struct parameter cannot be passed directly to Fiber as a `fiber.Handler`, Rays Fiber invokes them through a tightly optimized `reflect.Value.Call` wrapper:
  - `Method.Func`, the controller receiver `reflect.Value`, and the injected anonymous struct value are hoisted once at registration.
  - Per-request argument slices use stack-allocated fixed-size arrays (`[3]reflect.Value`, `[4]reflect.Value`, `[5]reflect.Value`).
  - Interface arguments (`fiber.Ctx`, `fiber.Req`, `fiber.Res`, `http.ResponseWriter`) preserve their exact interface `reflect.Type` via `reflect.ValueOf(&arg).Elem()`, avoiding per-request interface-implementation scans.
  - Nil error returns short-circuit before interface boxing.
- **Security Filter Chain (`rays-web-security`):** With stateless BasicAuth and `NoOpPasswordEncoder`, the full security filter chain adds **~668–762 ns/req** on top of `rays-no-security` (avg **+715 ns** plain string / **+745 ns** JSON) and **~668–931 ns/req** total vs. each variant's plain Fiber baseline (avg **+799 ns** plain string / **+830 ns** JSON) — still delivering **~960k–1.28M req/s** single-core on plain text and **~812k–957k req/s** on simple JSON. With BCrypt (cost 4) enabled on both sides, `rays-basic-auth` matches plain Fiber's `basicauth` middleware at **`1.00x`** (~1.6k req/s).

> **About `req/s`:** Throughput values shown in parentheses (`M/s`, `k/s`, `/s`) are **single-core theoretical throughput** derived directly from the median per-request latency (`1 / latency`), measured in-process via `fasthttp.RequestCtx` without network socket overhead.

## Putting the Overhead in Perspective (Canonical `fiber.Ctx` Example)

Using the **canonical `fiber.Ctx` handler** as a reference:

| Workload (`canonical`) | Baseline (`fiber`) | Annotated Direct (`rays-annotated`) | Annotated Factory (`rays-factory`) | Stateless BasicAuth (`rays-basic-auth-noop`) |
| :--- | ---: | ---: | ---: | ---: |
| Static `"Hello, World!"` string | 111ns (9.01M/s) | 280ns (3.57M/s) | **114ns (8.77M/s)** | 1.04µs (959.7k/s) / 782ns (1.28M/s)* |
| Minimal JSON (`{"message":"hello","status":200}`) | 300ns (3.33M/s) | 479ns (2.09M/s) | **306ns (3.27M/s)** | 1.23µs (812.3k/s) / 1.04µs (956.9k/s)* |
| Typical API endpoint (1 ms DB / service work) | 1.00ms (1.0k/s) | **~1.00ms (+0.02%)** | **~1.00ms (~0.00%)** | **~1.00ms (+0.08%)** |

\* Direct / factory variants respectively.

## Benchmark Methodology

The benchmark suites live in:
- [`internal/controllers/controller_benchmark_test.go`](https://github.com/BeamFoundry/rays-fiber/blob/main/internal/controllers/controller_benchmark_test.go) — compares every supported handler signature across `fiber`, `rays-factory`, and `rays-annotated` (each in its own `*fiber.App`, 18 routes, identical `fiber.Config` and tx-context binding).
- [`internal/security/security_benchmark_test.go`](https://github.com/BeamFoundry/rays-fiber/blob/main/internal/security/security_benchmark_test.go) — compares `canonical` and `canonical_factory` across `fiber-no-security`, `rays-no-security`, `rays-basic-auth-noop` (`NoOpPasswordEncoder`, CSRF disabled, `INFO` logging), `fiber-basic-auth` (BCrypt cost 4), and `rays-basic-auth` (BCrypt cost 4).

Sampling configuration (Ginkgo + `gomega/gmeasure`):
- Fast cases (`controllers`, `no-security`, and `rays-basic-auth-noop`): **50 warmup requests**, **1,000 samples × 250 requests** (250,000 measured requests per route case).
- BCrypt cases (`fiber-basic-auth`, `rays-basic-auth`, cost 4): **5 warmup requests**, **200 samples × 5 requests**.
- Two response workloads:
  1. **Plain String Response:** `"Hello, World!"`
  2. **Simple JSON Response:** `{"message":"hello","status":200}`

### Test Environment

- **CPU:** 13th Gen Intel Core i9-13900HX (32 CPUs, `x86_64`)
- **Go:** `go1.27.2 linux/amd64`
- **Rays:** `github.com/BeamFoundry/rays v0.6.0-rc.1` (controllers), `v0.6.0-rc.2` + `rays-web-security v0.5.0-rc.1` (security)
- **Fiber:** `github.com/gofiber/fiber/v3 v3.7.0`
- **fasthttp:** `github.com/valyala/fasthttp v1.81.0`
- **Metric shown:** Median of per-request batch averages (with single-core `req/s` = `1 / median`)

---

## Controller Benchmarks

### 1. Plain String Response (`"Hello, World!"`)

| Method | `fiber` | `rays-factory` | `rays-annotated` | `annotated / factory` |
| :--- | ---: | ---: | ---: | ---: |
| `canonical` | 148ns (6.76M/s)* | 111ns (9.01M/s) · 0.75x | 284ns (3.52M/s) · 1.92x | 2.56x |
| `canonical_void` | 114ns (8.77M/s) | 114ns (8.77M/s) · 1.00x | 249ns (4.02M/s) · 2.18x | 2.18x |
| `expr` | 122ns (8.20M/s) | 125ns (8.00M/s) · 1.02x | 326ns (3.07M/s) · 2.67x | 2.61x |
| `expr_void` | 124ns (8.06M/s) | 126ns (7.94M/s) · 1.02x | 288ns (3.47M/s) · 2.32x | 2.29x |
| `expr_nt` | 142ns (7.04M/s) | 142ns (7.04M/s) · 1.00x | 362ns (2.76M/s) · 2.55x | 2.55x |
| `expr_nt_void` | 143ns (6.99M/s) | 145ns (6.90M/s) · 1.01x | 321ns (3.12M/s) · 2.24x | 2.21x |
| `expr_nt_no` | 141ns (7.09M/s) | 143ns (6.99M/s) · 1.01x | 365ns (2.74M/s) · 2.59x | 2.55x |
| `expr_nt_no_void` | 144ns (6.94M/s) | 145ns (6.90M/s) · 1.01x | 321ns (3.12M/s) · 2.23x | 2.21x |
| `expr_nt_err` | 146ns (6.85M/s) | 143ns (6.99M/s) · 0.98x | 355ns (2.82M/s) · 2.43x | 2.48x |
| `expr_nt_err_void` | 146ns (6.85M/s) | 144ns (6.94M/s) · 0.99x | 325ns (3.08M/s) · 2.23x | 2.26x |
| `expr_nt_err_no` | 147ns (6.80M/s) | 144ns (6.94M/s) · 0.98x | 362ns (2.76M/s) · 2.46x | 2.51x |
| `expr_nt_err_no_void` | 152ns (6.58M/s) | 146ns (6.85M/s) · 0.96x | 327ns (3.06M/s) · 2.15x | 2.24x |
| `http_handler_func` | 2.05µs (488.0k/s) | 1.76µs (567.5k/s) · 0.86x | — | — |
| `http_handler` | 2.48µs (403.6k/s) | 2.00µs (499.0k/s) · 0.81x | — | — |
| `http_func` | 2.21µs (451.9k/s) | 2.08µs (479.6k/s) · 0.94x | 2.32µs (431.4k/s) · 1.05x | 1.11x |
| `fasthttp` | 130ns (7.69M/s) | 127ns (7.87M/s) · 0.98x | 247ns (4.05M/s) · 1.90x | 1.94x |
| `fasthttp_err` | 130ns (7.69M/s) | 127ns (7.87M/s) · 0.98x | 288ns (3.47M/s) · 2.22x | 2.27x |
| `fasthttp_handler` | 130ns (7.69M/s) *(fasthttp)* | 130ns (7.69M/s) · 1.00x | — | — |

\* Single-run scheduling/GC jitter on `fiber/canonical` (compare with `fiber/canonical_void` at `114ns` and the security suite's `fiber-no-security/canonical` at `111ns`).

**Summary (geometric mean overhead vs. plain `fiber`, common methods):**
- **`rays-factory`:** **`0.97x`** (all methods) | **`0.97x`** (Fiber / `fasthttp` methods)
- **`rays-annotated`:** `2.17x` (all methods) | **`2.28x`** (Fiber / `fasthttp` methods)
- **`annotated / factory`** (Fiber / `fasthttp` methods): **`2.34x`**

---

### 2. Simple JSON Response (`{"message":"hello","status":200}`)

| Method | `fiber` | `rays-factory` | `rays-annotated` | `annotated / factory` |
| :--- | ---: | ---: | ---: | ---: |
| `canonical` | 302ns (3.31M/s) | 297ns (3.37M/s) · 0.98x | 484ns (2.07M/s) · 1.60x | 1.63x |
| `canonical_void` | 309ns (3.24M/s) | 302ns (3.31M/s) · 0.98x | 447ns (2.24M/s) · 1.45x | 1.48x |
| `expr` | 313ns (3.19M/s) | 312ns (3.21M/s) · 1.00x | 527ns (1.90M/s) · 1.68x | 1.69x |
| `expr_void` | 326ns (3.07M/s) | 325ns (3.08M/s) · 1.00x | 488ns (2.05M/s) · 1.50x | 1.50x |
| `expr_nt` | 348ns (2.87M/s) | 349ns (2.87M/s) · 1.00x | 553ns (1.81M/s) · 1.59x | 1.58x |
| `expr_nt_void` | 346ns (2.89M/s) | 338ns (2.96M/s) · 0.98x | 521ns (1.92M/s) · 1.51x | 1.54x |
| `expr_nt_no` | 340ns (2.94M/s) | 350ns (2.86M/s) · 1.03x | 559ns (1.79M/s) · 1.64x | 1.60x |
| `expr_nt_no_void` | 350ns (2.86M/s) | 339ns (2.95M/s) · 0.97x | 530ns (1.89M/s) · 1.51x | 1.56x |
| `expr_nt_err` | 337ns (2.97M/s) | 334ns (2.99M/s) · 0.99x | 566ns (1.77M/s) · 1.68x | 1.69x |
| `expr_nt_err_void` | 351ns (2.85M/s) | 336ns (2.98M/s) · 0.96x | 520ns (1.92M/s) · 1.48x | 1.55x |
| `expr_nt_err_no` | 346ns (2.89M/s) | 339ns (2.95M/s) · 0.98x | 555ns (1.80M/s) · 1.60x | 1.64x |
| `expr_nt_err_no_void` | 341ns (2.93M/s) | 351ns (2.85M/s) · 1.03x | 522ns (1.92M/s) · 1.53x | 1.49x |
| `http_handler_func` | 2.77µs (361.4k/s) | 2.79µs (358.9k/s) · 1.01x | — | — |
| `http_handler` | 2.69µs (371.2k/s) | 2.68µs (373.7k/s) · 0.99x | — | — |
| `http_func` | 2.78µs (359.5k/s) | 2.75µs (363.5k/s) · 0.99x | 4.26µs (234.7k/s) · 1.53x | 1.55x |
| `fasthttp` | 329ns (3.04M/s) | 338ns (2.96M/s) · 1.03x | 445ns (2.25M/s) · 1.35x | 1.32x |
| `fasthttp_err` | 331ns (3.02M/s) | 329ns (3.04M/s) · 0.99x | 486ns (2.06M/s) · 1.47x | 1.48x |
| `fasthttp_handler` | 329ns (3.04M/s) *(fasthttp)* | 336ns (2.98M/s) · 1.02x | — | — |

**Summary (geometric mean overhead vs. plain `fiber`, common methods):**
- **`rays-factory`:** **`0.99x`** (all methods) | **`0.99x`** (Fiber / `fasthttp` methods)
- **`rays-annotated`:** **`1.54x`** (all methods) | **`1.54x`** (Fiber / `fasthttp` methods)
- **`annotated / factory`** (Fiber / `fasthttp` methods): **`1.55x`**

---

## Security Benchmarks (`rays-web-security`)

These benchmarks measure the overhead of `rays-web-security` with stateless `BasicAuth` (CSRF disabled, `INFO` logging) across both `NoOpPasswordEncoder` (isolating pure filter-chain overhead) and `BCryptPasswordEncoder` (cost 4, matching Fiber's `basicauth` middleware).

### 1. Security Plain String Response (`"Hello, World!"`)

| Method | `fiber (no-sec)` | `rays (no-sec)` | `rays (noop)` | `fiber (bcrypt)` | `rays (bcrypt)` | `noop / no-sec` |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `canonical` | 111ns (9.01M/s) | 280ns (3.57M/s) · 2.52x | 1.04µs (959.7k/s) · 9.39x | 631.33µs (1.6k/s) | 632.02µs (1.6k/s) · 1.00x | 3.72x |
| `canonical_factory` | 114ns (8.77M/s) | 114ns (8.77M/s) · 1.00x | 782ns (1.28M/s) · 6.86x | 629.92µs (1.6k/s) | 630.48µs (1.6k/s) · 1.00x | 6.86x |

**Summary (geometric mean overhead):**
- **`rays-no-security` vs. `fiber-no-security`:** `1.59x`
- **`rays-basic-auth-noop` vs. `fiber-no-security`:** `8.02x` (**avg +799 ns**)
- **`rays-basic-auth-noop` / `rays-no-security`:** `5.05x` (**avg +715 ns** pure security overhead)
- **`rays-basic-auth` vs. `fiber-basic-auth` (BCrypt):** **`1.00x`**

### 2. Security Simple JSON Response (`{"message":"hello","status":200}`)

| Method | `fiber (no-sec)` | `rays (no-sec)` | `rays (noop)` | `fiber (bcrypt)` | `rays (bcrypt)` | `noop / no-sec` |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `canonical` | 300ns (3.33M/s) | 479ns (2.09M/s) · 1.60x | 1.23µs (812.3k/s) · 4.10x | 630.94µs (1.6k/s) | 631.68µs (1.6k/s) · 1.00x | 2.57x |
| `canonical_factory` | 316ns (3.16M/s) | 306ns (3.27M/s) · 0.97x | 1.04µs (956.9k/s) · 3.31x | 630.73µs (1.6k/s) | 630.56µs (1.6k/s) · 1.00x | 3.42x |

**Summary (geometric mean overhead):**
- **`rays-no-security` vs. `fiber-no-security`:** `1.24x`
- **`rays-basic-auth-noop` vs. `fiber-no-security`:** `3.68x` (**avg +830 ns**)
- **`rays-basic-auth-noop` / `rays-no-security`:** `2.96x` (**avg +745 ns** pure security overhead)
- **`rays-basic-auth` vs. `fiber-basic-auth` (BCrypt):** **`1.00x`**

### Notes on Specific Rows

- **`http_handler_func`, `http_handler`, and `fasthttp_handler`** do not have annotated direct equivalents (`—`) because those signatures return handler values (`http.HandlerFunc`, `http.Handler`, `fasthttp.RequestHandler`) and are inherently factory-style methods.
- **`net/http` handlers (`http_*`)** take ~2–3 µs across all implementations (including plain Fiber) because Fiber must convert each `fasthttp.RequestCtx` to `http.ResponseWriter` / `*http.Request` via its `net/http` adaptor.

## Running the Benchmarks Yourself

You can reproduce these reports locally using the repository's `Makefile` targets:

```bash
# Run both controller and security benchmarks and print the median tables
make benchmark

# Run only one suite
make benchmark-controllers
make benchmark-security

# Inspect alternative statistics (median, mean, min, or max) from the saved report
BENCH_METRIC=mean make benchmark-report
BENCH_METRIC=min  make benchmark-report

# Remove the generated bench-report.json file
make clean
```
