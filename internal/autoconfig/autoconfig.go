package autoconfig

import (
	"embed"

	"github.com/BeamFoundry/rays"
	"github.com/BeamFoundry/rays-fiber/internal/controllers"

	. "github.com/BeamFoundry/rays/pkg/core"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"

	. "github.com/BeamFoundry/rays-web-security/pkg/config"
	. "github.com/BeamFoundry/rays-web-security/pkg/core"
)

//go:embed config/*.yaml
var configFS embed.FS

func init() {
	//nolint:errcheck // No need to test
	_ = rays.ApplicationContext().AddDefaultConfigFS(configFS)
}

// FiberAutoConfiguration conditionally registers Fiber autoconfiguration Beams
// only when the Fiber stack is actually used by the application.
type FiberAutoConfiguration struct {
	Configuration
}

var _, _ = any(&FiberAutoConfiguration{}).(Stereotype)

// SecurityEngine registers a [DefaultSecurityEngine] for Rays Fiber when at least one
// Fiber controller, path-mapped [FiberPathFilter], or [FiberServer]-annotated [HttpSecurity]
// is registered. Returning nil causes Rays to unregister the Beam so an inactive Fiber stack
// does not advertise itself when another web framework is selected (e.g., via ConditionalOnProfile).
func (this *FiberAutoConfiguration) SecurityEngine(
	that struct {
		httpSecurity map[string][]*HttpSecurity           `@:"Inject{GroupBy=FiberServer}"`
		controllers  []*controllers.FiberControllerConfig `@:"Inject"`
		filters      []FiberPathFilter                    `@:"Inject"`
	},
) SecurityEngine {
	if len(that.controllers) > 0 || controllers.HasMappedPathFilter(that.filters) || len(that.httpSecurity) > 0 {
		return DefaultSecurityEngine{}.New(controllers.FiberServerPrefix)
	}
	return nil
}
