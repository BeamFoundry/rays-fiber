---
title: "Idempotency"
weight: 16
---

# Idempotency Middleware

*📖 **Official Go Fiber Documentation:** [https://docs.gofiber.io/api/middleware/idempotency](https://docs.gofiber.io/api/middleware/idempotency)*

> **Storage Requirement:** This middleware uses a persistent storage backend. If `storage: null`, it defaults to the primary engine (usually `memory`). To configure a database like Redis, see [Storage Drivers](/docs/6-storage/).

> **Rollout Note:** Enabling or changing `IdempotencyKeyScope` changes both the storage key and lock key derivation. During a mixed rollout or rollback on a shared store, retries for operations completed under the previous key format will not match existing replay records until those records expire.


## Programmatic Configuration Interfaces

If your Controller implements any of the following methods, the `Idempotency` middleware will automatically bind them:

* `IdempotencyNext() func(fiber.Ctx) bool`
* `IdempotencyKeyHeaderValidate() func(string) error`
* `IdempotencyKeyScope() func(fiber.Ctx) string`
* `IdempotencyFingerprint() func(fiber.Ctx) []byte`
* `IdempotencyLocker() idempotency.Locker`
* `IdempotencyConfig(config *idempotency.Config)`

### Example: Configuring `Idempotency`

Here is an example of a controller embedding the middleware and implementing the `IdempotencyConfig` interface to mutate the underlying Fiber configuration:

```go
package controllers

import (
    "github.com/gofiber/fiber/v3/middleware/idempotency"
    . "github.com/BeamFoundry/rays-fiber/pkg/core"
    . "github.com/BeamFoundry/rays/pkg/core"
    . "github.com/BeamFoundry/rays/pkg/web"
    . "github.com/BeamFoundry/rays-fiber/pkg/middleware"
)

type MyIdempotencyController struct {
    FiberController
    RequestMapping `Path:"/example"`

    // 1. Embed the middleware
    Idempotency
}

// 2. Implement the configuration interface
func (this *MyIdempotencyController) IdempotencyConfig(config *idempotency.Config) {
    // Mutate the config directly for this controller
    // config.SomeProperty = SomeValue
}

var _, _ = any(&MyIdempotencyController{}).(Stereotype)
```
## Default YAML Configuration

The framework applies these default settings to the `"primary"` server. To override them, copy the properties you want to change into your `application.yaml` under `rays.fiber.servers.primary.idempotency`.

```yaml
rays:
  fiber:
    servers:
      primary:
        idempotency:
          lifetime: 30m
          keyHeader: "X-Idempotency-Key"
          replayHeader: ""
          keepResponseHeaders: []
          lock: "" # "" or "conflict" (default), or "memory"
          storage: null
          maxEntries: 0 # Only applies when storage is null; Fiber panics if > 0 with a custom storage
          requireKey: false
          disableValueRedaction: false
```

