# AGENTS.md — BeamFoundry Rays Fiber Guide

Guidance for developers and AI coding agents working on **BeamFoundry Rays Fiber** (`github.com/BeamFoundry/rays-fiber`).

## 1. Project Overview

**Rays Fiber** is the [Go Fiber v3](https://gofiber.io/) web framework integration module for the **BeamFoundry Rays** IoC container (`github.com/BeamFoundry/rays`). It turns Fiber servers, route groups, middlewares, storage engines, and security adapters into declaratively configured Rays Beams:

- **Declarative controllers & routing (`pkg/core`, `internal/controllers`)**: `FiberController` stereotype structs backed by a custom `BeamProvider` (`FiberControllerBeamProvider`) and `RequestMapping` tags (`github.com/BeamFoundry/rays/pkg/web`), supporting all Fiber v3 canonical, Express, `net/http`, and `fasthttp` handler signatures in both direct and zero-reflection startup factory forms.
- **Multi-server architecture & `FiberServer` attribute (`internal/controllers/server_attribute.go`, `app_config.go`)**: Derived `core.Server` attribute recording both `"FiberServer": "<name>"` (default `"primary"`) and parent `"Server": "rays.fiber.<name>"`, isolating Fiber servers from other web frameworks (such as `rays-echo`) under `rays-web-security`.
- **Global & path-scoped middleware filters (`FiberPathFilter`) and 30+ declarative middlewares (`pkg/middleware`, `pkg/middleware/contrib/otel`)**: Embeddable structs configured via YAML (`rays.fiber.servers.<name>.<mw>`) and `InnerBeamPostConstruct` parent interfaces, including `Timeout` (`FiberFilterHandler`) and `Otel` (`FiberPreTxHandler`).
- **Scoped per-controller error handling (`FiberErrorHandler`) & transaction context propagation (`bindTxContextHandler`)**: Route-scoped `fiber.ErrorHandler` overrides via `fiber.Locals` and automatic `TransactionManager.SetContext(c.Context())` binding ordered after `FiberPreTxHandler` middlewares (e.g., `Otel`).
- **Deep Rays Web Security integration (`internal/security`, `internal/autoconfig`)**: Conditional `SecurityEngine` registration (`"rays.fiber"`), `FiberSecurityAppHandler` / `FiberSecurityHandler` / `FiberSecurityRouter` adapters (including `TLSConnectionHandler` for mTLS/PreAuth), automatic stripping of conflicting `SecurityEventFilter` middlewares on `FiberPathFilter`, and `CsrfSecurityConfig` / `SessionSecurityConfig` hooks.
- **Pluggable storage drivers (`pkg/storage`)**: Built-in in-memory driver (`pkg/storage/drivers/memory`) plus 11 separate driver Go submodules (`sqlite3`, `aerospike`, `couchbase`, `etcd`, `memcache`, `mongodb`, `mysql`, `postgres`, `redis`, `rueidis`, `valkey`) resolved uniformly via `StorageProvider` (`"<driver>:<instance>"`).
- **Revamped HTML template engine & testing client (`pkg/template/html`, `pkg/testing`)**: `html/template`-based `fiber.Views` engine supporting nested layouts (`{{embed}}`), `embed.FS`, and `TestClient` / `CookieJar` helpers for in-process `app.Test(...)` specs.

- **Go version:** `1.27`
- **Repository topology:** Multi-module Go repository — root module (`github.com/BeamFoundry/rays-fiber`) plus 12 standalone Go submodules (`pkg/middleware/contrib/otel` and 11 `pkg/storage/drivers/*` modules; `memory` lives in the root module, and `docs/go.mod` is excluded from Go builds/preflight).
- **Core dependencies:** `github.com/BeamFoundry/rays` (`v0.6.0`), `github.com/BeamFoundry/rays-web-security` (`v0.5.0`), `github.com/gofiber/fiber/v3` (`v3.8.0`), `github.com/valyala/fasthttp` (`v1.85.0`), `github.com/gofiber/storage/memory/v2` (`v2.2.0`), `github.com/gofiber/template/v2` (`v2.2.2`), `github.com/go-playground/validator/v10`, plus `github.com/onsi/ginkgo/v2` and `github.com/onsi/gomega` for testing.

---

## 2. Repository Layout

```text
.
├── rays_fiber.go                        # Root entrypoint (package rays_fiber); blank-import registers autoconfig, controllers, core, middleware, storage
├── internal/
│   ├── autoconfig/
│   │   ├── autoconfig.go                # Embeds config/*.yaml via AddDefaultConfigFS; FiberAutoConfiguration conditional SecurityEngine
│   │   ├── autoconfig_test.go           # Ginkgo specs for default configs & conditional SecurityEngine registration
│   │   └── config/
│   │       ├── fiber.yaml               # Default rays.fiber.servers.primary address, fiber.Config, and fiber.ListenConfig
│   │       ├── fiberMiddleware.yaml     # Default per-middleware YAML properties under rays.fiber.servers.primary
│   │       └── fiberStorage.yaml        # Default rays.fiber.storage.<driver>.primary configs (primary: memory)
│   ├── controllers/
│   │   ├── server_attribute.go          # FiberServerEvaluator (DerivedBeamAttributeEvaluator: FiberServer + Server="rays.fiber.<name>")
│   │   ├── app_config.go                # FiberServersConfigurationProperties, FiberAppServerConfig (FiberConfig/FiberListenConfig + TLS)
│   │   ├── app_provider.go              # DefaultFiberAppProvider (Application BeamRunner, FiberAppProvider, Shutdown)
│   │   ├── beam_provider.go             # FiberControllerBeamProvider (BeamProvider attaching FiberControllerConfig to each FiberController)
│   │   ├── controller.go                # FiberControllerConfig: route registration, middleware shadowing, FiberErrorHandler scoping, tx binding
│   │   ├── controller_method.go         # ControllerMethod: reflection matching & dispatch for 33 Fiber v3 direct + factory signatures
│   │   ├── utils.go                     # FiberServerPrefix, legacy Server rejection, CopyPrivateToPublic, path-filter helpers
│   │   ├── controller_benchmark_test.go # //go:build benchmark Ginkgo/gmeasure controller dispatch benchmarks
│   │   └── *_test.go                    # Ginkgo controller, app provider, error handler, and tx-context-order specs
│   └── security/
│       ├── fiber_security.go            # FiberSecurityRouter, FiberSecurityHandler (SecurityHandler + TLSConnectionHandler), FiberSameSite
│       ├── security_handler.go          # FiberSecurityAppHandler (Prototype SecurityAppHandler, Csrf/Session wiring & extractors)
│       ├── security_benchmark_test.go   # //go:build benchmark Ginkgo/gmeasure security overhead benchmarks
│       └── *_test.go                    # Ginkgo security integration and internal specs
├── pkg/
│   ├── core/
│   │   └── interfaces.go                # Public contracts: FiberServer, FiberController, FiberPathFilter, FiberAppProvider, FiberConfig,
│   │                                    # FiberErrorHandler, FiberListenConfig, FiberHandler, FiberPreTxHandler, FiberFilterHandler,
│   │                                    # StorageEngine, StorageProvider
│   ├── middleware/
│   │   ├── internal/config.go           # Generic FiberMwConfig[T] ConfigurationProperties resolving per-server config
│   │   ├── *.go / *_test.go             # 30 built-in declarative middlewares (29 FiberHandler + Timeout FiberFilterHandler)
│   │   ├── _template.go / _template_test.go  # Ignored blueprint template for authoring new middlewares (leading underscore)
│   │   └── contrib/otel/                # Standalone Go submodule (UNIT_SUBMODULES): Otel middleware (FiberPreTxHandler)
│   ├── storage/
│   │   ├── storage.go                   # Blank-imports memory driver and internal StorageProviderService
│   │   ├── internal/provider.go         # StorageProviderService: resolves "default" and "<driver>[:<instance>]" with caching
│   │   └── drivers/
│   │       ├── memory/                  # Built-in memory StorageEngine (part of root module)
│   │       ├── sqlite3/                 # Standalone Go submodule (UNIT_SUBMODULES; pure unit tests, no Docker)
│   │       └── {aerospike,couchbase,etcd,memcache,mongodb,mysql,postgres,redis,rueidis,valkey}/
│   │                                    # 10 standalone Go submodules (DOCKER_SUBMODULES; testcontainers suites)
│   ├── template/html/                   # Revamped html/template Views engine for Fiber v3 (layouts, embed.FS, reload)
│   └── testing/                         # TestClient, CookieJar, embedded login view testdata for app.Test(...) specs
├── docs/                                # Hugo documentation site (own docs/go.mod; excluded from root Go checks)
├── scripts/
│   ├── bench_report.go                  # Renders formatted ASCII tables from Ginkgo --json-report benchmark output
│   ├── check-coverage.awk               # Enforces exact 100% statement coverage (no rounding)
│   ├── release-lib.sh                   # Shared Git & go.mod helpers (exempts same-repo submodule parent replaces)
│   ├── release-preflight.sh             # Read-only prerelease / release verification (main & next)
│   └── prepare-release.sh               # Linear next -> main promotion branch helper
├── Makefile                             # Multi-module dev, lint, test, coverage, driver, benchmark, cross-build, and release entrypoints
└── .golangci.yml                        # golangci-lint v2 configuration (with scoped submodule replace exclusion)
```

> **Note on `_`-prefixed files:** `pkg/middleware/_template.go` and `pkg/middleware/_template_test.go` are starter blueprints intentionally ignored by the Go toolchain via the leading underscore. Do not import them.

---

## 3. Architecture & Core APIs

### 3.1 Bootstrapping & Auto-Configuration (`rays_fiber.go`, `internal/autoconfig/autoconfig.go`)

Consumers blank-import `_ "github.com/BeamFoundry/rays-fiber"` alongside `github.com/BeamFoundry/rays` (and optionally `_ "github.com/BeamFoundry/rays-web-security"` and any external storage/contrib submodules):

```go
package main

import (
    "os"

    "github.com/BeamFoundry/rays"
    _ "github.com/BeamFoundry/rays-fiber"
    _ "github.com/BeamFoundry/rays-web-security"
)

func main() {
    ctx := rays.ApplicationContext()
    if err := ctx.Initialize(); err != nil {
        err.LogErrorWithStackTrace()
        os.Exit(1)
    }
    ctx.Run()
}
```

Importing `rays-fiber` triggers:

1. **`internal/autoconfig.init()`**: Registers embedded `config/fiber.yaml`, `config/fiberMiddleware.yaml`, and `config/fiberStorage.yaml` via `rays.ApplicationContext().AddDefaultConfigFS(configFS)`.
2. **`FiberAutoConfiguration.SecurityEngine`**: Conditionally registers `DefaultSecurityEngine{}.New("rays.fiber")` **only** when at least one `FiberController`, path-mapped `FiberPathFilter`, or `FiberServer`-annotated `*HttpSecurity` Beam is present. Returning `nil` unregisters the engine so an inactive Fiber stack does not conflict when another web framework (e.g., `rays-echo`) is selected via `ConditionalOnProfile`.
3. **Core Beams**: `FiberServerEvaluator`, `FiberServersConfigurationProperties`, `FiberAppServerConfig`, `DefaultFiberAppProvider` (`Application` / `BeamRunner`), `FiberControllerBeamProvider`, `FiberSecurityAppHandler` (`Prototype`), `StorageProviderService`, and the default `memory` `StorageEngine`.

### 3.2 Multi-Server Configuration & `FiberServer` Attribute (`internal/controllers/server_attribute.go`, `app_config.go`)

- **Default YAML tree (`rays.fiber.servers.primary`)**: Defines `address` (`":3000"`), `config` (`fiber.Config` fields mapped via `CopyPrivateToPublic`), and `listener` (`fiber.ListenConfig` fields, including `shutdownTimeout: 10s` and `tlsMinVersion: 0x0303`).
- **Adding secondary servers**: Duplicate the default config tree in `main.go` before `ctx.Initialize()` with `ctx.CopyDefaultConfig("rays.fiber.servers.primary", "rays.fiber.servers.admin-api")`, then override keys under `rays.fiber.servers.admin-api` in `application.yaml`.
- **`FiberServer` attribute (required over bare `core.Server`)**:
  - Embed `FiberServer` (untagged for `"primary"`, or ``FiberServer `Name:"admin-api"` ``) on `FiberController`, `FiberPathFilter`, `FiberConfig`, `FiberListenConfig`, and `*HttpSecurity` factory parameter structs.
  - `FiberServerEvaluator` implements `DerivedBeamAttributeEvaluator`: sets `"FiberServer": "<name>"` (default `"primary"`) and parent `"Server": "rays.fiber.<name>"`.
  - **Legacy `core.Server` rejection**: Embedding bare `core.Server` on a `FiberController`, `FiberPathFilter`, `FiberConfig`, or `FiberListenConfig` fails initialization with `LegacyServerAttribute` (`validateNoLegacyServerAnnotation`).
- **Programmatic customizers (`FiberConfig` & `FiberListenConfig`)**:
  - `FiberAppServerConfig.Config(name)` applies all `FiberConfig` Beams grouped by `FiberServer`, then wraps `config.ErrorHandler` to dispatch per-controller `FiberErrorHandler`s stored in `fiber.Locals` before falling back to the global `ErrorHandler` or `fiber.DefaultErrorHandler`.
  - `FiberAppServerConfig.Listener(name)` inspects `FiberListenConfig` Beams grouped by `FiberServer`: for the first customizer also implementing `certs.ServerTLSProvider` returning a non-nil `*tls.Config`, it sets `listener.TLSConfig` and invokes `certs.ServerTLSCustomizer.CustomizeServerTLS` if implemented, then calls `FiberListenConfig(&listener)` on every customizer.

### 3.3 `FiberController`, `RequestMapping`, Method Signatures & Dispatch (`internal/controllers/controller.go`, `controller_method.go`, `beam_provider.go`)

`FiberControllerBeamProvider` pairs every `FiberController` Beam with a `FiberControllerConfig` child Beam whose `PostConstruct()` registers its routes onto the resolved `*fiber.App`:

```go
type UserController struct {
    FiberController
    RequestMapping `Path:"/api/users"`
    Logger

    userService *UserService `@:"Inject"`
}

var _, _ = any(&UserController{}).(Stereotype)

func (this *UserController) GetUser(
    _ struct {
        RequestMapping `Method:"GET" Path:"/:id"`
    },
    ctx fiber.Ctx,
) error {
    return ctx.JSON(this.userService.FindByID(ctx.Params("id")))
}
```

Key routing and dispatch invariants:

- **Group vs. method `RequestMapping`**:
  - Struct-level `RequestMapping` with a non-empty `Path` mounts endpoints under `app.Group(path)`. If omitted (or empty `Path`), routes mount directly on `app` and every endpoint method **must** specify a non-empty `Path` (otherwise the method is logged as an error and skipped).
  - Method-level `Method` defaults to `GET` and supports `GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE`, `CONNECT`, `OPTIONS`, `TRACE`, `QUERY`, and `ALL` (`RequestMappingMethod` enum).
  - A `FiberController` with a struct-level `Path` and **zero** handler methods mounts its embedded middlewares via `app.Use(path, ...)` (legacy pattern; prefer `FiberPathFilter` for middleware-only groups).
- **33 supported Fiber v3 handler signatures (`ControllerMethod`):**
  - **Direct methods** (with or without leading anonymous `struct{ ... }`; note Fiber v3 uses value interface `fiber.Ctx`, not `*fiber.Ctx`):
    - Canonical: `func(fiber.Ctx) error`, `func(fiber.Ctx)`
    - Express (10 variants): `func(fiber.Req, fiber.Res[, func() [error] | func(error) [error]]) [error]`
    - Standard library: `func(http.ResponseWriter, *http.Request)`
    - `fasthttp`: `func(*fasthttp.RequestCtx)`, `func(*fasthttp.RequestCtx) error`
  - **Factory methods** (require leading anonymous `struct{ ... }` and zero other params; invoked **once at startup** for zero request-time reflection overhead):
    - Return any of `fiber.Handler`, `func(fiber.Ctx)`, Express handler variants, `http.Handler`, `http.HandlerFunc`, `func(http.ResponseWriter, *http.Request)`, `fasthttp.RequestHandler`, `func(*fasthttp.RequestCtx)`, or `func(*fasthttp.RequestCtx) error`.
  - Direct methods without an anonymous struct parameter use `reflect.ValueOf(instance).Method(idx).Interface()` (also zero reflection per request); direct methods with an anonymous struct allocate a fixed stack array `[N]reflect.Value` per call.
- **Method-level anonymous struct injection**: `container.InjectMethodAnnotedValue(aValue, instance)` injects any `@:"Inject"` fields and runs `InnerBeamPostConstruct` on embedded middlewares declared inside the method's anonymous struct parameter.

### 3.4 `FiberPathFilter` & Middleware Mounting (`internal/controllers/app_provider.go`)

`FiberPathFilter` embeds `Component` (not `Controller`) and mounts embedded `FiberHandler` middlewares on its target `FiberServer` (default `"primary"`) during `DefaultFiberAppProvider.customize`:

- **No `RequestMapping` (or empty `Path`)**: Global middleware via `app.Use(handlers...)`.
- **`RequestMapping` with `Path` only**: Prefix middleware via `app.Use(path, handlers...)`.
- **`RequestMapping` with both `Path` and `Method`**: Method-scoped route registration via `app.Add(...)` / `app.All(...)` — use Fiber wildcards (e.g., `Path:"/api/*"`) if matching sub-paths.
- **Server activation rule (`DefaultFiberAppProvider.PostConstruct`)**: A configured server in `rays.fiber.servers` is automatically instantiated if it has at least one `FiberController` (via `Provide`), a path-mapped `FiberPathFilter` (`HasMappedPathFilter`), or a `FiberServer`-annotated `*HttpSecurity` Beam. Servers with only unmapped global `FiberPathFilter`s and no controllers/security are not started automatically.

### 3.5 Declarative Middlewares, `FiberFilterHandler`, `FiberPreTxHandler` & OpenTelemetry (`pkg/middleware`, `pkg/middleware/contrib/otel`)

- **30 built-in middlewares in `pkg/middleware`** (dot-import `. "github.com/BeamFoundry/rays-fiber/pkg/middleware"`):
  - **`FiberHandler` (29):** `BasicAuth`, `Cache`, `Compress`, `Cors`, `Csrf`, `Deprecation`, `EarlyData`, `EncryptCookie`, `EnvVar`, `Etag`, `ExpVar`, `Favicon`, `HealthCheck`, `Helmet`, `HostAuthorization`, `Idempotency`, `KeyAuth`, `Limiter`, `Logger`, `Paginate`, `Pprof`, `Recover`, `Redirect`, `RequestID`, `ResponseTime`, `Rewrite`, `Session`, `SSE`, `Static`.
  - **`FiberFilterHandler` (1):** `Timeout` — wraps the route handler (`Filter(fiber.Handler) fiber.Handler`); **only supported on `FiberController`** (and method anonymous structs), not `FiberPathFilter`. Multiple `FiberFilterHandler`s are applied in declaration order (outermost first via reverse wrapping).
- **Contrib submodule (`pkg/middleware/contrib/otel`)**:
  - `Otel` implements `FiberHandler` **and** `FiberPreTxHandler` (`PreTxBinding()`).
  - Auto-wires optional `oteltrace.TracerProvider`, `otelmetric.MeterProvider`, and `propagation.TextMapPropagator` Beams, reads YAML properties under `rays.fiber.servers.<name>.otel` (including `capturedLocals`, e.g., `httpPolicy`), and supports parent hook interfaces (`OtelNext`, `OtelOptions`, `OtelCustomAttributes`, `OtelCustomResponseAttributes`, etc.).
- **Middleware configuration pattern**:
  - Each middleware embeds an injected `*FiberMwConfig[<mw>Config]` (reads `rays.fiber.servers.<server>.<mw>`, falling back to `"primary"`).
  - Its `PostConstruct(parent any) Error` (`InnerBeamPostConstruct`) inspects `parent` for optional per-callback interfaces (e.g., `LoggerNext`, `CorsConfig`, `LimiterConfig`) to customize the Fiber config struct per controller or filter.
- **Controller vs. method middleware scoping**: `filteredHandlers` excludes any controller-level middleware type that is also declared on *any* endpoint method's anonymous struct. For those middleware types, only routes explicitly declaring that middleware in their method anonymous struct receive it (using the controller-level configured instance), while any *new* middleware type declared solely on a method's anonymous struct is instantiated per-route. Keep controller-level vs. per-route middleware placement intentional and verify behavior with tests.
- **`Limiter` + `AtomicFixedWindow` note**: `Limiter.PostConstruct` checks whether `cfg.Storage` implements `fiber.IncrementStorage` when using `limiter.AtomicFixedWindow` or `*limiter.AtomicFixedWindow` and logs a warning if not (Fiber falls back to `FixedWindow`). As of `github.com/gofiber/storage/memory/v2 v2.2.0`, the built-in `memory` driver implements `fiber.IncrementStorage`.

### 3.6 `FiberErrorHandler` & Transaction Context Binding (`internal/controllers/controller.go`, `app_provider.go`)

- **Per-controller `FiberErrorHandler`**:
  - Any `FiberController` implementing `ErrorHandler() fiber.ErrorHandler` gets its routes bracketed by `enter` / `wrap` / `leave` handlers (`scopeErrorHandler`), storing the active handler in `fiber.Locals` (`errorHandlerLocalKey{}`).
  - Correctly restores inherited/outer error handlers when control leaves a controller group (`leave`), handles wrapped/uncomparable errors (`sameError` / `matchesError`), and survives downstream panics and reroutes.
  - Takes precedence over global `FiberConfig.ErrorHandler` and `fiber.DefaultErrorHandler`; returning `nil` from `ErrorHandler()` falls back to the global handler.
- **Transaction context binding (`bindTxContextHandler`)**:
  - Binds `c.Context()` into the optional `core.TransactionManager` (`txMgr.SetContext(c.Context())`, restoring the previous context via `defer`).
  - When `rays-web-security` is active on a server, `DefaultFiberAppProvider` installs `bindTxContextHandler` globally **before** `SecurityFilterChain.Initialize` (so security providers/repositories see the request context).
  - On individual controller routes, `FiberControllerConfig` partitions middlewares into `preTxHandlers` (implementing `FiberPreTxHandler`, such as `Otel`) and `postTxHandlers`, inserting `bindTxContextHandler` **after** `preTxHandlers` whenever either `len(preTxHandlers) > 0` (to re-bind the enriched tracing context) or the server has no global tx binding.

### 3.7 Rays Web Security Integration (`internal/security/`)

- **`FiberSecurityAppHandler`** (`Component` + `Prototype`): Forged per secured server with `PrototypeContextProxyType` (`*fiber.App`) and `PrototypeContextProxyInstance` (server name).
  - Embeds `Session` and `Csrf` middlewares and implements `SecurityAppHandler`, `SessionConfig`, and `CsrfConfig`.
  - Delegates optional customization to injected `Optional[CsrfSecurityConfig]` and `Optional[SessionSecurityConfig]` Beams (passing the server name and `*csrf.Config` / `*session.Config`).
  - Extracts CSRF tokens from form field `_csrf` or header `X-Csrf-Token` (`CsrfExtractor`), exposes the generated token in `fiber.Locals(c, "Csrf", token)`, and sets `fiber.Locals(c, "httpPolicy", ...)` in `PostAuthorizationFilter` (which `Otel`'s `capturedLocals` can record on spans).
- **`FiberSecurityHandler`**: Implements both `SecurityHandler` and `TLSConnectionHandler` (exposing `c.RequestCtx().TLSConnectionState()` for verified mTLS / `PreAuthFilter` support), and maps `http.SameSite` via `FiberSameSite`.
- **Auto-disabled `FiberPathFilter` middlewares**: When `chain.HasHttpSecurity("rays.fiber.<name>")` is true, `DefaultFiberAppProvider` strips any `FiberPathFilter` middleware marked with `SecurityEventFilter` (`BasicAuth`, `KeyAuth`, `Csrf`, `Session`) so they do not conflict with `rays-web-security`.
- **Multi-engine note**: When multiple `SecurityEngine` Beams exist (e.g., `rays-fiber` + `rays-echo`), every `*HttpSecurity` factory targeting Fiber must embed `FiberServer` (untagged for `"primary"`, or ``FiberServer `Name:"<server>"` ``).

### 3.8 Storage Drivers & `StorageProvider` (`pkg/storage/`)

- **`StorageProviderService`** (`Service` implementing `StorageProvider`) injects the primary `fiber.Storage` and `map[string]StorageEngine` keyed by each driver's `Qualifier`.
- **`Provide(name string)`**:
  - `"default"` -> returns the primary `fiber.Storage` (selected by `rays.fiber.storage.primary`, default `"memory"`).
  - `"<driver>"` -> resolves `"<driver>:primary"` (cached per `(provider, instance)` pair); falls back to primary if `<driver>` is unknown.
  - `"<driver>:<instance>"` -> calls `engine.Storage(instance)` (create extra instances via `ctx.CopyDefaultConfig("rays.fiber.storage.<driver>.primary", "rays.fiber.storage.<driver>.<instance>")`).
- **Drivers**:
  - Root module: `memory` (`pkg/storage/drivers/memory`)
  - Unit submodule: `sqlite3` (`pkg/storage/drivers/sqlite3`, `mattn/go-sqlite3`, in-memory default `"file::memory:"`)
  - Docker submodules: `aerospike`, `couchbase`, `etcd`, `memcache`, `mongodb`, `mysql`, `postgres`, `redis`, `rueidis`, `valkey`

### 3.9 HTML Template Engine & Testing Utilities (`pkg/template/html/`, `pkg/testing/`)

- **`pkg/template/html`**: Fiber v3 `fiber.Views` implementation wrapping `html/template` with `{{embed}}` single/nested layouts, `include` / `toHTML` helpers, `Reload` mode, `Verbose` logging, and `http.FileSystem` / `embed.FS` support (`html.New`, `html.NewFileSystem`).
- **`pkg/testing`**:
  - `TestClient{}.New(app)` wraps `app.Test(req)` with a stateful `CookieJar` (`GET`, `POST`, `CookieJar()`, `GetCookieValue(name)`) for end-to-end controller, session, CSRF, and form-login tests without binding a TCP port.
  - `DefaultFiberAppProvider` implements `FiberAppProvider`: obtain the initialized `*fiber.App` in tests via `GetBeamScopedInstance[FiberAppProvider]().Provide(reflect.TypeFor[*MyController]())`.

### 3.10 Lifecycle Management & Graceful Shutdown (`internal/controllers/app_provider.go`)

- `DefaultFiberAppProvider` embeds `Application` and implements `BeamRunner` (`Run(wg *sync.WaitGroup)`) and `BeamShutdown` (`Shutdown() Error`).
- `Run` starts `app.Listen(address, listener)` in a goroutine (`wg.Go`) for every initialized server and snapshots each server's effective `ShutdownTimeout` (default `10s`, or unbounded when `< 0`).
- `Shutdown` stops every initialized server via `app.ShutdownWithContext(ctx)`:
  - Ignores `fiber.ErrNotRunning`; wraps real drain errors (including `context.DeadlineExceeded`) with `ShutdownError`.
  - Contains `OnPreShutdown` hook panics per server, drains the underlying `app.Server()` directly as a fallback, continues stopping remaining servers, and returns the first error while logging subsequent errors.

---

## 4. Coding Standards & Conventions

### Formatting & Linting (`.golangci.yml`, `.editorconfig`)

- **Indentation:** Tabs in `.go` and `Makefile`; 2 spaces in `.yml`, `.yaml`, `.json`, `.md`; LF line endings.
- **Formatters (`golangci-lint fmt`):** `gofmt`, `gofumpt` (`module-path: github.com/BeamFoundry/rays-fiber`, `extra.group-params: true`, `extra.clothe-returns: false`), and `goimports`.
- **Key enabled linters:**
  - `govet` (`enable-all: true`, including `fieldalignment` — keep struct fields ordered for optimal alignment).
  - `grouper`: single grouped `import (...)` block per file.
  - `forbidigo`: `print`, `println`, and `fmt.Print*` are forbidden.
  - `wrapcheck`: external errors must be wrapped (`github.com/BeamFoundry/*`, `github.com/gofiber/fiber/*`, and `github.com/valyala/fasthttp` are ignored).
  - `nolintlint`: every `//nolint:<linter>` directive **must** specify exact linter name(s) and an explanation (`//nolint:gocritic // Constructor`).
  - `gomoddirectives`: disallows local `replace` directives **except** the scoped rule allowing `replace github.com/BeamFoundry/rays-fiber => ../../../..` inside `pkg/(middleware/contrib/otel|storage/drivers/[^/]+)/go.mod`.
  - `testpackage` (`skip-regexp: ^$`), `tagalign` (strict), `tagliatelle` (`json: snake`), `containedctx`, `contextcheck`, `exhaustive` (`default-signifies-exhaustive: true`), `errorlint`, `gosec` (`audit: true`, excluding `G104`), `gocritic`, `ginkgolinter`, `loggercheck`, `sloglint`, `usestdlibvars`, `unparam`, `unconvert`, `misspell` (US English).

### Project-Specific Go Idioms

- **Dot imports:** Idiomatic across this repository for Rays, Rays Web Security, and Rays Fiber packages (`. "github.com/BeamFoundry/rays/pkg/core"`, `. "github.com/BeamFoundry/rays/pkg/lang"`, `. "github.com/BeamFoundry/rays/pkg/web"`, `. "github.com/BeamFoundry/rays-fiber/pkg/core"`, `. "github.com/BeamFoundry/rays-fiber/pkg/middleware"`).
- **Method receivers:** Consistently named `this` across controllers, security, middleware, and storage packages (`e` in `pkg/template/html`).
- **Value-receiver constructors:** `MyType{}.New(...)` (with `//nolint:gocritic // Constructor` where `hugeParam` triggers).
- **Stereotype reachability:** Retain every `Stereotype` struct with `var _, _ = any(&MyType{}).(Stereotype)` (and `BeamProvider` / `DerivedBeamAttributeEvaluator` equivalents).
- **Encapsulation:** Keep `@:"Inject"` and `ConfigurationProperties` fields unexported.
- **Pure-Go cross builds:** Root and all 12 submodules must cross-compile with `CGO_ENABLED=0` for `linux/amd64`, `darwin/arm64`, and `windows/amd64` (`make build-check`).

### Multi-Module & Workspace Hygiene (`go.mod` / `go.work`)

- **Local parent `replace` in submodules:** Every submodule under `pkg/middleware/contrib/otel` and `pkg/storage/drivers/*` carries:
  - `github.com/BeamFoundry/rays-fiber vX.Y.Z // x-release-please-version` (updated automatically by `release-please` `extra-files`), and
  - `replace github.com/BeamFoundry/rays-fiber => ../../../..` so `GOWORK=off` checks, CI, and code reviewers evaluate submodules against the local parent module without requiring a `go.work` file.
- **No external local `replace` directives:** Never add local `replace` directives to root `go.mod` or pointing outside this repository; `gomoddirectives` and `scripts/release-lib.sh` reject them.
- **`mysql` submodule quirk:** `pkg/storage/drivers/mysql` requires `go mod tidy -e` (`TIDY_E_SUBMODULES` in `Makefile`) because upstream `github.com/gofiber/storage/mysql/v2` references an untagged test-only module (`github.com/gofiber/storage/testhelpers/tck v1.0.0`).
- **Standalone verification (`GOWORK=off`):** `mod-check`, `build-check`, `vulncheck`, `deps-outdated`, and release scripts enforce `GOWORK=off` (`GOWORK_STANDALONE ?= off`) to verify each module graph independently.

### Testing Requirements

- **Exact 100% statement coverage is mandatory.** `make test` runs `scripts/check-coverage.awk` on the root module and each `UNIT_SUBMODULES` coverprofile (`otel`, `sqlite3`) and fails if even a single statement is uncovered (no rounding to `100.0%`). `make test-drivers` enforces the same 100% gate on `DOCKER_SUBMODULES`.
- **Test style:** Use **Ginkgo v2** + **Gomega** with `github.com/BeamFoundry/rays/pkg/testing` (`AddBeamFor`, `GetContainer`, `GetBeamScopedInstance`, `GetLogger`) and `rays-fiber/pkg/testing` (`TestClient`).
- **Global container hygiene:** `rays.ApplicationContext()` is process-global; rely on `rays/pkg/testing`'s automatic per-spec container reset and avoid leaking global state across `It` blocks.
- **Benchmarks behind build tag:** Keep controller and security benchmarks behind `//go:build benchmark` with `Label("benchmark")` so `make test` never runs or skips them, while `make build-check` still compiles them (`-tags=benchmark`).

---

## 5. Development Workflow & Makefile Targets

This repository uses a self-documenting, multi-module `Makefile` (`.DEFAULT_GOAL := help`, `.NOTPARALLEL:`) aligned with `rays` and `rays-web-security`, extended with submodule iteration (`UNIT_SUBMODULES`, `DOCKER_SUBMODULES`, `TIDY_E_SUBMODULES`), Docker driver testing, and Ginkgo/`gmeasure` benchmark reporting. Run `make` or `make help` to view the live target list.

### Toolchain Prerequisites

- **Go 1.27+** (required by `go.mod`, including `go fix -diff`; `CGO_ENABLED=1` and a C toolchain are required for the default `--race` detector in `make test` and for running `sqlite3` tests).
- **`golangci-lint` v2** (configured by `.golangci.yml` `version: "2"` with linters and `gofmt`/`gofumpt`/`goimports` formatters).
- **`ginkgo` v2** (resolved automatically from `go.mod` via `go run github.com/onsi/ginkgo/v2/ginkgo`; override with `GINKGO=ginkgo`).
- **Docker** (optional; required only for `make test-drivers`).

Key Make variables: `GO`, `GOLANGCI_LINT`, `GOLANGCI_CONFIG`, `GINKGO`, `GINKGO_FLAGS`, `GOVULNCHECK_VERSION`, `GOVULNCHECK`, `COVERPROFILE`, `GOWORK_STANDALONE` (default `off`), `BENCH_REPORT` (default `bench-report.json`), `BENCH_METRIC` (default `median`). Release preflight targets accept `RELEASE_NO_FETCH=1` and `SKIP_VULNCHECK=1`; `make prepare-release` accepts `RELEASE_BRANCH`, `DROP_NEXT_RELEASES=1`, `RUN_CHECKS=1`, and `RELEASE_NO_FETCH=1`.

### Target Categories

#### Pre-commit (Mutating)

| Target | Command / Dependencies | Purpose |
| :--- | :--- | :--- |
| `make fix` | `go fix ./...` (root + all 12 submodules) | Apply Go automated code fixes and modernizers (`cmd/fix`) |
| `make fmt` | `golangci-lint fmt ./...` (root + all 12 submodules) | Format Go files using `.golangci.yml` formatters (`gofmt`, `gofumpt`, `goimports`) |
| `make tidy` | `go mod tidy` (root + all 12 submodules; `-e` for `mysql`) | Tidy `go.mod` and `go.sum` across all modules (opt-in; not run by `pre-commit`) |
| `make pre-commit` | `fix` -> `fmt` | Run source-mutating pre-commit tasks in order |

#### Quality Gates (Read-Only — May Reject Code)

| Target | Command / Dependencies | Purpose |
| :--- | :--- | :--- |
| `make vet` | `go vet ./...` (root + all 12 submodules) | Run Go static analysis |
| `make fmt-check` | `golangci-lint fmt --diff ./...` (root + all 12 submodules) | Fail if any file diverges from `.golangci.yml` formatting |
| `make fix-check` | `go fix -diff ./...` (root + all 12 submodules) | Fail if any `go fix` modernization is pending |
| `make mod-check` | `GOWORK=off go mod verify` + `go mod tidy -diff` (root + all 12 submodules; `-e` for `mysql`) | Verify module checksums and `go.mod`/`go.sum` tidiness without modifying files |
| `make lint` | `golangci-lint run ./...` (root + all 12 submodules) | Run all linters configured in `.golangci.yml` |
| `make test` | Root Ginkgo (`--skip-package` for submodules) + `UNIT_SUBMODULES` (`otel`, `sqlite3`) + `scripts/check-coverage.awk` | Run all non-Docker Ginkgo suites with `--race --covermode=atomic` and enforce **exact 100% statement coverage** |
| `make test-drivers` | `DOCKER_SUBMODULES` (10 testcontainers storage drivers) + `scripts/check-coverage.awk` | Opt-in Docker storage driver test suites with `--race` and exact 100% statement coverage |
| `make build-check` | `CGO_ENABLED=0 GOWORK=off` builds (`linux/amd64`, `darwin/arm64`, `windows/amd64`) + `go test -tags=benchmark -run='^$' ./...` (root + all 12 submodules) | Verify cross-OS no-CGO production builds and test/benchmark compilation across all modules |
| `make vulncheck` | `GOWORK=off $(GOVULNCHECK) ./...` (root + all 12 submodules) | Scan for reachable CVEs via `govulncheck` (requires network; pinned to `GOVULNCHECK_VERSION`) |
| `make check` | `vet` -> `fmt-check` -> `fix-check` -> `mod-check` -> `lint` -> `test` | Complete offline read-only CI / code-rejection gate |

#### Release Preflight (Read-Only)

Backed by `scripts/release-preflight.sh` (sharing helpers in `scripts/release-lib.sh`, running with `export GOWORK=off`):

| Target | Command / Dependencies | Purpose |
| :--- | :--- | :--- |
| `make prerelease` | `scripts/release-preflight.sh prerelease` | Preflight before cutting an RC on `next`: enforces clean `next` == `origin/next`, non-shallow history, full `origin/main` -> `next` commit sync (`git cherry` + `-x` trailers) and `go.mod` non-regression across root and all `pkg/**/go.mod` submodules, runs `check`, `build-check`, and `vulncheck`, and reports `deps-outdated` + commits since last root tag |
| `make release` | `scripts/release-preflight.sh release` | Preflight before cutting a stable release on `main`: enforces clean `main` == `origin/main`, rejects disallowed dev dependency versions (SemVer prereleases, direct pseudo-versions, external local-path replaces; exempts exact `// x-release-please-version` entries and same-repo `pkg/**/go.mod` parent replaces `github.com/BeamFoundry/rays-fiber => ../../../..`), runs `check`, `build-check`, and `vulncheck`, and reports `deps-outdated`, `main` <-> `next` sync, and commits since last root tag |

#### Release Promotion (Mutating)

Backed by `scripts/prepare-release.sh` (sharing helpers in `scripts/release-lib.sh`, running with `export GOWORK=off`):

| Target | Command / Dependencies | Purpose |
| :--- | :--- | :--- |
| `make prepare-release` | `scripts/prepare-release.sh` | Create a local promotion branch (default `release/vX.Y.Z` derived from `.release-please-next-manifest.json`, else `release/prepare-main`) from `origin/next` rebased linearly onto `origin/main` (`--no-update-refs`), auditing `main` -> `next` sync, `go.mod` dev versions, and tree equivalence; supports `DROP_NEXT_RELEASES=1` and `RUN_CHECKS=1` without modifying `main`, `next`, or pushing to `origin` |

#### Informative (Non-Gating)

| Target | Command / Dependencies | Purpose |
| :--- | :--- | :--- |
| `make benchmark` | `$(GINKGO) run --tags=benchmark --label-filter=benchmark --json-report="$(BENCH_REPORT)" ./internal/controllers ./internal/security` + `benchmark-report` | Run controller and security Ginkgo/`gmeasure` benchmarks and render summary tables |
| `make benchmark-controllers` | Runs controller benchmarks only + `benchmark-report` | Measure controller dispatch overhead (`fiber` vs `rays-factory` vs `rays-annotated`) |
| `make benchmark-security` | Runs security benchmarks only + `benchmark-report` | Measure Fiber + `rays-web-security` request-path overhead |
| `make benchmark-report` | `go run scripts/bench_report.go -metric="$(BENCH_METRIC)" "$(BENCH_REPORT)"` | Render tables (`median`, `mean`, `min`, `max`) from saved benchmark JSON |
| `make coverage` | `go tool cover -func=...` across root and `UNIT_SUBMODULES` (auto-regenerates if stale) | Print per-function and total statement coverage without enforcing 100% |
| `make deps-outdated` | `GOWORK=off go list -m -u` across root and all 12 submodules | List direct `go.mod` dependencies with newer versions available |

#### General & Workflow

| Target | Command / Dependencies | Purpose |
| :--- | :--- | :--- |
| `make` / `make help` | Built-in `awk` help printer | Display categorized targets and descriptions |
| `make all` | `check` | Alias for the full read-only verification suite |
| `make validate` | `pre-commit` -> `vet` -> `mod-check` -> `lint` -> silent `test` | Primary local/agent verification loop (prints Ginkgo output only on failure or uncovered statements) |
| `make clean` | Removes `$(COVERPROFILE)`, `coverage.txt`, `bench-report.json`, and submodule coverage artifacts | Clean generated coverage and benchmark files |

### Dual-Branch & Release Workflow (`main` / `next`)

- **Conventional Commits** (`feat:`, `fix:`, `perf:`, `chore:`, `feat!:`, etc.) drive automated versioning via `release-please` (`.github/workflows/release.yml`), updating root and all 12 submodule tags and `// x-release-please-version` pins in lockstep.
- **`main`** holds stable releases (`vX.Y.Z`, tracked in `.release-please-manifest.json`), Dependabot dependency updates (root `go.mod`), hotfixes, and automatic Hugo docs deployment (`.github/workflows/hugo.yml`).
- **`next`** holds pre-releases (`vX.Y.Z-rc.N`, tracked in `.release-please-next-manifest.json`, `skip-changelog: true`), active feature development, breaking changes, and `rays` / `rays-web-security` upgrades.
- **Syncing `main` -> `next`:** Always cherry-pick hotfixes and Dependabot commits from `main` onto `next` using `git cherry-pick -x <sha>` (never rebase `next` across published RC tags). Keep the `(cherry picked from commit ...)` trailer — including via `git commit --allow-empty` if `next` already carries the newer version — so `make prerelease` and `make prepare-release` recognize the commit as synced. When merging a PR targeting `next` that contains `cherry-pick -x` commits, prefer **Rebase and merge** so individual commit trailers remain intact.
- **Dependency update discipline (`go.mod` / `go.sum`):** Because Dependabot watches `/` on `main`, land shared third-party dependency updates on `main` first, cherry-pick them onto `next` with `git cherry-pick -x`, and then upgrade `github.com/BeamFoundry/rays` / `github.com/BeamFoundry/rays-web-security` across root and all 12 submodules on `next`.
- **Promoting `next` -> `main`:** Run `make prepare-release` (optionally with `RUN_CHECKS=1`), review the linear promotion branch, fast-forward local `main` (`git checkout main && git merge --ff-only <branch> && git push origin main`), run `make release` before merging the `release-please` PR on GitHub, and delete the temporary promotion branch.
- **Documentation:** Update `docs/content/docs/` (and `README.md` where applicable) when changing public APIs, middleware options, or controller behavior. Do not commit generated `docs/public/` output.

### Recommended Agent Workflow

1. **Iterate with focused checks:** Run targeted package suites (e.g., `go run github.com/onsi/ginkgo/v2/ginkgo run ./internal/controllers` or `./pkg/middleware`) or individual gates (`make test`, `make lint`, `make vet`) while editing.
2. **Validate before finishing:** Run `make validate` and `make build-check` before committing or opening a PR. Run `make tidy` only when dependencies intentionally change; run `make test-drivers` when modifying Docker storage drivers (requires Docker).
3. **Audit performance-sensitive changes:** When modifying `internal/controllers` dispatch or `internal/security` request paths, run `make benchmark` (or `make benchmark-controllers` / `make benchmark-security`) before and after to guard against request-path regressions.
4. **Respect linter & coverage gates:** Maintain exact 100% statement coverage across all tested modules and never add blanket `//nolint` directives.
5. **Clean up artifacts:** Run `make clean` to remove generated `coverprofile.out`, `coverage.txt`, or `bench-report.json` files before pushing.
