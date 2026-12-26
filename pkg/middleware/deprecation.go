package middleware

import (
	"time"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/lang"

	. "github.com/BeamFoundry/rays-fiber/pkg/middleware/internal"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/deprecation"
)

// DeprecationNext is an interface a [github.com/BeamFoundry/rays-fiber/pkg/core.FiberController]
// or a [github.com/BeamFoundry/rays-fiber/pkg/core.FiberPathFilter] may implement,
// if it uses [Deprecation], to indicate when to skip this middleware.
//
// Please see the [deprecation] middleware configuration documentation.
//
// [deprecation]: https://docs.gofiber.io/middleware/deprecation/#config
type DeprecationNext interface {
	DeprecationNext() func(fiber.Ctx) bool
}

// DeprecationConfig is an interface a [github.com/BeamFoundry/rays-fiber/pkg/core.FiberController]
// or a [github.com/BeamFoundry/rays-fiber/pkg/core.FiberPathFilter] may implement,
// if it uses [Deprecation], to review the [deprecation.Config] that will be configured by [Deprecation].
//
// Please see the [deprecation] middleware configuration documentation.
//
// [deprecation]: https://docs.gofiber.io/middleware/deprecation/#config
type DeprecationConfig interface {
	DeprecationConfig(config *deprecation.Config)
}

type deprecationConfigurationProperties struct {
	deprecation *time.Time
	sunset      *time.Time
	link        string
	sunsetLink  string
}

type deprecationConfig struct {
	deprecation deprecationConfigurationProperties
}

var _, _ = any(&FiberMwConfig[deprecationConfig]{}).(Stereotype)

func (this *deprecationConfig) Config() deprecation.Config {
	config := deprecation.ConfigDefault

	if this.deprecation.deprecation != nil {
		config.Deprecation = *this.deprecation.deprecation
	}
	if this.deprecation.sunset != nil {
		config.Sunset = *this.deprecation.sunset
	}
	config.Link = this.deprecation.link
	config.SunsetLink = this.deprecation.sunsetLink

	return config
}

// [Deprecation] is a middleware to be defined directly as an anonymous member inside a
// [github.com/BeamFoundry/rays-fiber/pkg/core.FiberController] or
// [github.com/BeamFoundry/rays-fiber/pkg/core.FiberPathFilter].
//
// NOTE: Fiber requires at least one of Deprecation, Sunset, Link, or SunsetLink to be set
// (via YAML properties or [DeprecationConfig]); otherwise [deprecation.New] panics.
//
// # Example
//
//	type LegacyController struct {
//		FiberController
//		RequestMapping `Path:"/v1"`
//		Deprecation
//	}
//
//	func (this *LegacyController) DeprecationConfig(config *deprecation.Config) {
//		config.Link = "https://example.com/deprecation"
//	}
//
// # Configuration
//
// Its configuration is done through Rays configuration properties and through interfaces the parent
// [github.com/BeamFoundry/rays-fiber/pkg/core.FiberController] or
// [github.com/BeamFoundry/rays-fiber/pkg/core.FiberPathFilter] may implement.
// Those interfaces are [DeprecationNext].
//
// Also, the parent container may implement [DeprecationConfig] to receive a pointer to the [deprecation.Config]
// that will be used.
//
// Please see those interface definitions and the [deprecation] middleware documentation.
//
// # Properties mapping :
//
//	rays:
//		fiber:
//			servers:
//				primary:
//					deprecation:
//						deprecation: null
//						sunset: null
//						link: ""
//						sunsetLink: ""
//
// [deprecation]: https://docs.gofiber.io/middleware/deprecation/#config
//
//nolint:dupword // Needed
type Deprecation struct {
	config *FiberMwConfig[deprecationConfig] `@:"Inject"`
	cfg    *deprecation.Config
}

// PostConstruct implements [github.com/BeamFoundry/rays/pkg/core.InnerBeamPostConstruct].
func (this *Deprecation) PostConstruct(parent any) Error {
	this.cfg = new(this.config.GetConfig(parent).Config())
	if next, ok := parent.(DeprecationNext); ok {
		this.cfg.Next = next.DeprecationNext()
	}
	if config, ok := parent.(DeprecationConfig); ok {
		config.DeprecationConfig(this.cfg)
	}
	return nil
}

// Handler implements [github.com/BeamFoundry/rays-fiber/pkg/core.FiberHandler].
func (this *Deprecation) Handler() fiber.Handler {
	return deprecation.New(*this.cfg)
}
