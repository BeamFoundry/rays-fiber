package autoconfig_test

import (
	"reflect"
	"testing"

	"github.com/gofiber/fiber/v3"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/BeamFoundry/rays-fiber/internal/controllers"

	_ "github.com/BeamFoundry/rays"
	_ "github.com/BeamFoundry/rays-fiber"
	_ "github.com/BeamFoundry/rays-web-security"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/testing"
	. "github.com/BeamFoundry/rays/pkg/web"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"

	. "github.com/BeamFoundry/rays-web-security/pkg/config"
	. "github.com/BeamFoundry/rays-web-security/pkg/core"
)

func TestAutoconfig(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Internal/Autoconfig Suite")
}

type TestNoOpMiddleware struct{}

func (this *TestNoOpMiddleware) Handler() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		return ctx.Next()
	}
}

type TestGlobalOnlyPathFilter struct {
	TestNoOpMiddleware
	FiberPathFilter
}

type TestMappedPathFilter struct {
	TestNoOpMiddleware
	FiberPathFilter
	RequestMapping `Path:"/status"`
}

type TestUnannotatedSecurityConfig struct {
	Configuration
}

func (this *TestUnannotatedSecurityConfig) HttpSecurity() *HttpSecurity {
	return (&HttpSecurityBuilder{}).
		AnyRequest().PermitAll().
		Build()
}

type TestFiberAnnotatedSecurityConfig struct {
	Configuration
}

func (this *TestFiberAnnotatedSecurityConfig) HttpSecurity(
	_ struct {
		FiberServer
	},
) *HttpSecurity {
	return (&HttpSecurityBuilder{}).
		AnyRequest().PermitAll().
		Build()
}

type TestPlainController struct {
	Controller
}

func (this *TestPlainController) Ping(
	_ struct {
		RequestMapping `Path:"/ping" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	return ctx.SendString("pong")
}

type TestProfiledFiberController struct {
	FiberController
	ConditionalOnProfile `Name:"fiber"`
}

func (this *TestProfiledFiberController) Ping(
	_ struct {
		RequestMapping `Path:"/ping" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	return ctx.SendString("pong")
}

var _ = Describe("Fiber Autoconfig", func() {
	Describe("Default YAML configuration", func() {
		It("embeds and loads default fiber configuration from internal/autoconfig/config", func() {
			GetContainer().EnableScanning()
			Expect(GetContainer().Initialize()).To(Succeed())

			addr, ok := GetContainer().ConfigValue("rays.fiber.servers.primary.address")
			Expect(ok).To(BeTrue())
			Expect(addr).To(Equal(":3000"))

			primaryStorage, ok := GetContainer().ConfigValue("rays.fiber.storage.primary")
			Expect(ok).To(BeTrue())
			Expect(primaryStorage).To(Equal("memory"))
		})
	})

	Describe("FiberAutoConfiguration.SecurityEngine", func() {
		It("does not register SecurityEngine when only global filters and unannotated HttpSecurity exist", func() {
			AddBeamFor(&TestGlobalOnlyPathFilter{})
			AddBeamFor(&TestUnannotatedSecurityConfig{})
			GetContainer().EnableScanning()
			Expect(GetContainer().Initialize()).To(Succeed())

			beams := GetContainer().FindBeams(reflect.TypeFor[SecurityEngine]())
			Expect(beams).To(BeEmpty())

			provider := GetBeamScopedInstance[*controllers.DefaultFiberAppProvider]()
			Expect(provider.HasApp("primary")).To(BeFalse())
		})

		It("registers SecurityEngine when a plain Controller is registered", func() {
			AddBeamFor(&TestPlainController{})
			GetContainer().EnableScanning()
			Expect(GetContainer().Initialize()).To(Succeed())

			engine := GetBeamDefaultInstance[SecurityEngine]()
			Expect(engine).NotTo(BeNil())
			Expect(engine.ServerPrefix()).To(Equal("rays.fiber"))

			provider := GetBeamScopedInstance[*controllers.DefaultFiberAppProvider]()
			Expect(provider.HasApp("primary")).To(BeTrue())
		})

		It("registers SecurityEngine when a path-mapped FiberPathFilter is registered", func() {
			AddBeamFor(&TestMappedPathFilter{})
			GetContainer().EnableScanning()
			Expect(GetContainer().Initialize()).To(Succeed())

			engine := GetBeamDefaultInstance[SecurityEngine]()
			Expect(engine).NotTo(BeNil())
			Expect(engine.ServerPrefix()).To(Equal("rays.fiber"))

			provider := GetBeamScopedInstance[*controllers.DefaultFiberAppProvider]()
			Expect(provider.HasApp("primary")).To(BeTrue())
		})

		It("registers SecurityEngine and enables server when a FiberServer-annotated HttpSecurity is registered", func() {
			AddBeamFor(&TestFiberAnnotatedSecurityConfig{})
			GetContainer().EnableScanning()
			Expect(GetContainer().Initialize()).To(Succeed())

			engine := GetBeamDefaultInstance[SecurityEngine]()
			Expect(engine).NotTo(BeNil())
			Expect(engine.ServerPrefix()).To(Equal("rays.fiber"))

			chain := GetBeamDefaultInstance[SecurityFilterChain]()
			hasSec, err := chain.HasHttpSecurity("rays.fiber.primary")
			Expect(err).NotTo(HaveOccurred())
			Expect(hasSec).To(BeTrue())

			provider := GetBeamScopedInstance[*controllers.DefaultFiberAppProvider]()
			Expect(provider.HasApp("primary")).To(BeTrue())
		})

		It("does not register SecurityEngine or start a server when profile-gated controllers are inactive", func() {
			Expect(GetContainer().SetActiveProfiles([]string{"echo"})).To(Succeed())
			AddBeamFor(&TestProfiledFiberController{})
			AddBeamFor(&TestGlobalOnlyPathFilter{})
			AddBeamFor(&TestUnannotatedSecurityConfig{})
			GetContainer().EnableScanning()
			Expect(GetContainer().Initialize()).To(Succeed())

			beams := GetContainer().FindBeams(reflect.TypeFor[SecurityEngine]())
			Expect(beams).To(BeEmpty())

			provider := GetBeamScopedInstance[*controllers.DefaultFiberAppProvider]()
			Expect(provider.HasApp("primary")).To(BeFalse())
		})

		It("registers SecurityEngine and starts the server when profile-gated controllers are active", func() {
			Expect(GetContainer().SetActiveProfiles([]string{"fiber"})).To(Succeed())
			AddBeamFor(&TestProfiledFiberController{})
			GetContainer().EnableScanning()
			Expect(GetContainer().Initialize()).To(Succeed())

			engine := GetBeamDefaultInstance[SecurityEngine]()
			Expect(engine).NotTo(BeNil())
			Expect(engine.ServerPrefix()).To(Equal("rays.fiber"))

			provider := GetBeamScopedInstance[*controllers.DefaultFiberAppProvider]()
			Expect(provider.HasApp("primary")).To(BeTrue())
		})
	})
})
