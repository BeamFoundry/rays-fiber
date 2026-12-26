---
title: "Deprecation"
weight: 6
---

# Deprecation Middleware

*📖 **Official Go Fiber Documentation:** [https://docs.gofiber.io/middleware/deprecation](https://docs.gofiber.io/middleware/deprecation)*

> **⚠️ Configuration Requirement:** Fiber requires at least one of `deprecation`, `sunset`, `link`, or `sunsetLink` to be set (either via YAML properties or `DeprecationConfig`); otherwise `deprecation.New` panics.

## Programmatic Configuration Interfaces

If your Controller implements any of the following methods, the `Deprecation` middleware will automatically bind them:

* `DeprecationNext() func(fiber.Ctx) bool`
* `DeprecationConfig(config *deprecation.Config)`

### Example: Configuring `Deprecation`

Here is an example of a controller embedding the middleware and implementing the `DeprecationConfig` interface to mutate the underlying Fiber configuration:

```go
package controllers

import (
    "time"

    "github.com/gofiber/fiber/v3/middleware/deprecation"
    . "github.com/BeamFoundry/rays-fiber/pkg/core"
    . "github.com/BeamFoundry/rays/pkg/core"
    . "github.com/BeamFoundry/rays/pkg/web"
    . "github.com/BeamFoundry/rays-fiber/pkg/middleware"
)

type MyLegacyController struct {
    FiberController
    RequestMapping `Path:"/v1"`

    // 1. Embed the middleware
    Deprecation
}

// 2. Implement the configuration interface
func (this *MyLegacyController) DeprecationConfig(config *deprecation.Config) {
    config.Deprecation = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
    config.Link = "https://example.com/deprecation"
}

var _, _ = any(&MyLegacyController{}).(Stereotype)
```

## Default YAML Configuration

The framework applies these default settings to the `"primary"` server. To override them, copy the properties you want to change into your `application.yaml` under `rays.fiber.servers.primary.deprecation`.

```yaml
rays:
  fiber:
    servers:
      primary:
        deprecation:
          deprecation: null
          sunset: null
          link: ""
          sunsetLink: ""
```
