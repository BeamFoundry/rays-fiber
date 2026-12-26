---
title: "Limiter"
weight: 18
---

# Limiter Middleware

*📖 **Official Go Fiber Documentation:** [https://docs.gofiber.io/api/middleware/limiter](https://docs.gofiber.io/api/middleware/limiter)*

> **Atomic Window Note:** `handler: atomic` (`limiter.AtomicFixedWindow`) enforces a single fleet-wide counter only when all participating replicas use a shared `fiber.Storage` implementing `fiber.IncrementStorage` and run in atomic mode. If the resolved storage does not implement `fiber.IncrementStorage`, Rays logs a warning at startup and Fiber falls back to `FixedWindow`.


## Programmatic Configuration Interfaces

If your Controller implements any of the following methods, the `Limiter` middleware will automatically bind them:

* `LimiterNext() func(fiber.Ctx) bool`
* `LimiterMaxFunc() func(c fiber.Ctx) int`
* `LimiterExpirationFunc() func(c fiber.Ctx) time.Duration`
* `LimiterKeyGenerator() func(fiber.Ctx) string`
* `LimiterLimitReached() fiber.Handler`
* `LimiterConfig(config *limiter.Config)`

### Example: Configuring `Limiter`

Here is an example of a controller embedding the middleware and implementing the `LimiterConfig` interface to mutate the underlying Fiber configuration:

```go
package controllers

import (
    "github.com/gofiber/fiber/v3/middleware/limiter"
    . "github.com/BeamFoundry/rays-fiber/pkg/core"
    . "github.com/BeamFoundry/rays/pkg/core"
    . "github.com/BeamFoundry/rays/pkg/web"
    . "github.com/BeamFoundry/rays-fiber/pkg/middleware"
)

type MyLimiterController struct {
    FiberController
    RequestMapping `Path:"/example"`

    // 1. Embed the middleware
    Limiter
}

// 2. Implement the configuration interface
func (this *MyLimiterController) LimiterConfig(config *limiter.Config) {
    // Mutate the config directly for this controller
    // config.SomeProperty = SomeValue
}

var _, _ = any(&MyLimiterController{}).(Stereotype)
```
## Default YAML Configuration

The framework applies these default settings to the `"primary"` server. To override them, copy the properties you want to change into your `application.yaml` under `rays.fiber.servers.primary.limiter`.

```yaml
rays:
  fiber:
    servers:
      primary:
        limiter:
          handler: fixed # fixed, sliding, or atomic
          maxConn: 5 # Renamed from max
          expiration: 1m
          disableHeaders: false
          disableValueRedaction: false
          skipFailedRequests: false
          skipSuccessfulRequests: false
```

