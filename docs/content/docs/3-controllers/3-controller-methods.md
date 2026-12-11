---
title: "Controller Methods"
weight: 3
---

# Controller Methods

Rays Fiber supports every handler signature accepted by [Fiber v3](https://docs.gofiber.io/guide/routing#handler-types) — canonical `fiber.Ctx` handlers, Express-style `(fiber.Req, fiber.Res, next)` handlers, standard `net/http` handlers, and low-level `fasthttp` handlers.

Each handler type can be declared on a `FiberController` using two primary patterns:

1. **Annotated Direct Methods** — declare the anonymous annotation struct as the first parameter, followed directly by the handler parameters.
2. **Annotated Factory Methods** — take **only** the anonymous annotation struct and return the handler function (or `http.Handler`), which is called once at startup so request handling runs with **zero reflection**.

## How Method Discovery Works

When a `FiberController` is initialized, Rays Fiber inspects all exported methods on the controller type and matches them against its supported handler signatures.

### The Anonymous Annotation Struct

The first parameter of an annotated controller method must be an **unnamed struct** (value `struct{ ... }` or pointer `*struct{ ... }`). That struct can declare:

- `RequestMapping` with `Path` and optional `Method` struct tags.
- Per-route middlewares (`FiberHandler`) and filters (`FiberFilterHandler`, such as `Timeout`).
- Injected dependencies using `@:"Inject"`.

If `Method` is omitted from `RequestMapping`, it defaults to `GET`. Supported `Method` values are:

`GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE`, `CONNECT`, `OPTIONS`, `TRACE`, `QUERY`, `ALL`

If the controller itself does not define a struct-level `RequestMapping` `Path`, every endpoint method **must** specify a non-empty `Path` tag.

> **Note on unannotated methods:** If a controller defines a struct-level `RequestMapping` `Path`, Rays Fiber will also recognize exported methods that omit the anonymous struct parameter and directly match one of the non-factory handler signatures (or `func() http.Handler` / `func() http.HandlerFunc`). Those methods are always registered as `GET` on the controller's base path and cannot declare per-method routing tags, middlewares, or filters. For almost all controllers, prefer **annotated direct** or **annotated factory** methods.

## Annotated Direct vs. Annotated Factory Methods

| Aspect | Annotated Direct Method | Annotated Factory Method |
| :--- | :--- | :--- |
| **Syntax** | `func (c *Ctrl) Get(_ struct{ RequestMapping ... }, ctx fiber.Ctx) error` | `func (c *Ctrl) Get(_ struct{ RequestMapping ... }) fiber.Handler` |
| **Startup** | Method & receiver reflection values are hoisted once at registration | Factory method is invoked **once** at registration to obtain the handler |
| **Request-time dispatch** | Optimized `reflect.Value.Call` (~180 ns for canonical `fiber.Ctx`; varies by signature and workload) | Native Go call — **zero reflection** (`1.00x`–`1.02x` geomean vs. plain Fiber) |
| **When to use** | Default choice for clean, concise endpoint code | Ultra-low-latency hot paths, reusable handler builders, or `http.Handler` / `http.HandlerFunc` / `fasthttp.RequestHandler` returns |

### Factory Method Rules & Notes

- **Anonymous struct required:** Factory methods returning Fiber, Express, `func(http.ResponseWriter, *http.Request)`, or `fasthttp` handlers require the anonymous struct first parameter. This prevents zero-argument controller hooks (such as `ErrorHandler() fiber.ErrorHandler` or `FiberHandler.Handler() fiber.Handler`) from being misidentified as HTTP routes.
- **Executed once at registration:** A factory method runs only once during `PostConstruct` when routes are registered — not on every HTTP request. Any pre-computation or closure setup done inside the factory body happens at startup.
- **Nil return safety:** If a factory returns `nil` (including a typed `nil` function or `http.Handler`), Rays Fiber detects it and passes `nil` through without wrapping it in filters, preventing a broken route from silently being registered.
- **Filters & per-controller error handlers:** `FiberFilterHandler` (e.g., `Timeout`) and `FiberErrorHandler` automatically adapt and wrap all Fiber canonical, Express-style, and `fasthttp` handlers (both direct and factory). Standard `net/http` handlers remain native so Fiber's `Config.BodyLimit` enforcement is preserved.

## Supported Method Signatures

Below is the complete catalog of controller method signatures supported by Rays Fiber. In all signatures, `_ struct{ ... }` represents an anonymous struct containing `RequestMapping` (and optional per-route middlewares, filters, or injections).

### 1. Fiber Canonical Handlers

The standard Fiber v3 handler signatures using `fiber.Ctx`. Note that `fiber.Handler` is a type alias for `func(fiber.Ctx) error`, so both forms are identical in Go's type system.

| Variant | Annotated Direct Signature | Annotated Factory Signature |
| :--- | :--- | :--- |
| **Canonical** | `(_ struct{...}, ctx fiber.Ctx) error` | `(_ struct{...}) fiber.Handler` |
| **Canonical (void)** | `(_ struct{...}, ctx fiber.Ctx)` | `(_ struct{...}) func(fiber.Ctx)` |

```go
type GreetingController struct {
    FiberController
    RequestMapping `Path:"/greetings"`
}

// Annotated direct canonical handler
func (this *GreetingController) Hello(
    _ struct {
        RequestMapping `Method:"GET" Path:"/hello"`
    },
    ctx fiber.Ctx,
) error {
    return ctx.SendString("Hello, World!")
}

// Annotated factory canonical handler (zero reflection at request time)
func (this *GreetingController) FastHello(
    _ struct {
        RequestMapping `Method:"GET" Path:"/fast-hello"`
    },
) fiber.Handler {
    return func(ctx fiber.Ctx) error {
        return ctx.SendString("Hello, World!")
    }
}

// Void canonical handler (direct)
func (this *GreetingController) FireAndForget(
    _ struct {
        RequestMapping `Method:"POST" Path:"/ping"`
    },
    ctx fiber.Ctx,
) {
    _ = ctx.SendStatus(fiber.StatusNoContent)
}
```

### 2. Express-Style Handlers

Fiber v3 supports Express-style handlers taking `(fiber.Req, fiber.Res)` with optional `next` continuation callbacks. Rays Fiber supports all 10 variants in both direct and factory forms.

| Variant | Annotated Direct Signature | Annotated Factory Signature |
| :--- | :--- | :--- |
| **Express** | `(_ struct{...}, req fiber.Req, res fiber.Res) error` | `(_ struct{...}) func(fiber.Req, fiber.Res) error` |
| **Express (void)** | `(_ struct{...}, req fiber.Req, res fiber.Res)` | `(_ struct{...}) func(fiber.Req, fiber.Res)` |
| **Express + `next() error`** | `(_ struct{...}, req fiber.Req, res fiber.Res, next func() error) error` | `(_ struct{...}) func(fiber.Req, fiber.Res, func() error) error` |
| **Express + `next() error` (void)** | `(_ struct{...}, req fiber.Req, res fiber.Res, next func() error)` | `(_ struct{...}) func(fiber.Req, fiber.Res, func() error)` |
| **Express + `next()`** | `(_ struct{...}, req fiber.Req, res fiber.Res, next func()) error` | `(_ struct{...}) func(fiber.Req, fiber.Res, func()) error` |
| **Express + `next()` (void)** | `(_ struct{...}, req fiber.Req, res fiber.Res, next func())` | `(_ struct{...}) func(fiber.Req, fiber.Res, func())` |
| **Express + `next(error) error`** | `(_ struct{...}, req fiber.Req, res fiber.Res, next func(error) error) error` | `(_ struct{...}) func(fiber.Req, fiber.Res, func(error) error) error` |
| **Express + `next(error) error` (void)** | `(_ struct{...}, req fiber.Req, res fiber.Res, next func(error) error)` | `(_ struct{...}) func(fiber.Req, fiber.Res, func(error) error)` |
| **Express + `next(error)`** | `(_ struct{...}, req fiber.Req, res fiber.Res, next func(error)) error` | `(_ struct{...}) func(fiber.Req, fiber.Res, func(error)) error` |
| **Express + `next(error)` (void)** | `(_ struct{...}, req fiber.Req, res fiber.Res, next func(error))` | `(_ struct{...}) func(fiber.Req, fiber.Res, func(error))` |

```go
// Express-style direct handler
func (this *UserController) GetProfile(
    _ struct {
        RequestMapping `Method:"GET" Path:"/profile/:id"`
    },
    req fiber.Req,
    res fiber.Res,
) error {
    return res.JSON(fiber.Map{"id": req.Params("id")})
}

// Express-style factory handler with next callback
func (this *UserController) AuditAndContinue(
    _ struct {
        RequestMapping `Method:"GET" Path:"/audit"`
    },
) func(fiber.Req, fiber.Res, func() error) error {
    return func(req fiber.Req, res fiber.Res, next func() error) error {
        res.Set("X-Audited", "true")
        return next()
    }
}
```

### 3. Standard Library `net/http` Handlers

Useful for integrating existing `net/http` handlers or third-party HTTP libraries into a `FiberController`.

| Variant | Annotated Direct Signature | Annotated Factory Signature |
| :--- | :--- | :--- |
| **`http` function** | `(_ struct{...}, w http.ResponseWriter, r *http.Request)` | `(_ struct{...}) func(http.ResponseWriter, *http.Request)` |
| **`http.HandlerFunc`** | — | `(_ struct{...}) http.HandlerFunc` |
| **`http.Handler`** | — | `(_ struct{...}) http.Handler` |

> **`http.Handler` & `http.HandlerFunc` are factory-only:** Returning an `http.Handler` or `http.HandlerFunc` naturally lets you wire any existing Go standard library handler (for example `http.FileServer`, Prometheus `promhttp.Handler()`, or custom `ServeHTTP` types) directly onto a controller route.

```go
// Direct net/http handler
func (this *LegacyController) Status(
    _ struct {
        RequestMapping `Method:"GET" Path:"/status"`
    },
    w http.ResponseWriter,
    r *http.Request,
) {
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write([]byte("ok"))
}

// Factory returning an http.Handler (e.g. third-party or stdlib handler)
func (this *LegacyController) Metrics(
    _ struct {
        RequestMapping `Method:"GET" Path:"/metrics"`
    },
) http.Handler {
    return myExistingHTTPHandler
}
```

### 4. `fasthttp` Handlers

For direct access to the underlying `*fasthttp.RequestCtx`. Because `fasthttp.RequestHandler` is a defined type (`type RequestHandler func(*fasthttp.RequestCtx)`), Rays Fiber accepts both `fasthttp.RequestHandler` and plain `func(*fasthttp.RequestCtx)` factory return types.

| Variant | Annotated Direct Signature | Annotated Factory Signature |
| :--- | :--- | :--- |
| **`fasthttp` handler** | `(_ struct{...}, ctx *fasthttp.RequestCtx)` | `(_ struct{...}) func(*fasthttp.RequestCtx)` |
| **`fasthttp.RequestHandler`** | — | `(_ struct{...}) fasthttp.RequestHandler` |
| **`fasthttp` + `error`** | `(_ struct{...}, ctx *fasthttp.RequestCtx) error` | `(_ struct{...}) func(*fasthttp.RequestCtx) error` |

```go
// Direct fasthttp handler returning error
func (this *RawController) Echo(
    _ struct {
        RequestMapping `Method:"GET" Path:"/echo"`
    },
    ctx *fasthttp.RequestCtx,
) error {
    ctx.SetBodyString("raw fasthttp response")
    return nil
}

// Factory returning fasthttp.RequestHandler (zero reflection at request time)
func (this *RawController) FastEcho(
    _ struct {
        RequestMapping `Method:"GET" Path:"/fast-echo"`
    },
) fasthttp.RequestHandler {
    return func(ctx *fasthttp.RequestCtx) {
        ctx.SetBodyString("raw fasthttp response")
    }
}
```

## Choosing the Right Style

- Start with **annotated direct methods** (typically `(_ struct{...}, ctx fiber.Ctx) error`) — they are concise, idiomatic, and add ~180 ns of dispatch overhead for canonical handlers (exact overhead varies by signature and workload).
- Switch to **annotated factory methods** on ultra-high-throughput, sub-microsecond endpoints (or whenever wrapping an existing `http.Handler`, `http.HandlerFunc`, or `fasthttp.RequestHandler`) to match plain Fiber's dispatch speed with zero reflection.

See [Benchmarks & Overhead](../4-benchmarks/) for the full 1,000-sample benchmark report comparing plain Fiber, annotated factory methods, and annotated direct methods.
