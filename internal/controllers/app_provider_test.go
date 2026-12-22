package controllers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"

	"github.com/gofiber/fiber/v3"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	_ "github.com/BeamFoundry/rays"
	_ "github.com/BeamFoundry/rays-fiber"
	_ "github.com/BeamFoundry/rays-web-security"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/lang"
	. "github.com/BeamFoundry/rays/pkg/testing"
	. "github.com/BeamFoundry/rays/pkg/web"

	. "github.com/BeamFoundry/rays-fiber/internal/controllers"
	. "github.com/BeamFoundry/rays-fiber/internal/security"
	. "github.com/BeamFoundry/rays-fiber/pkg/core"

	. "github.com/BeamFoundry/rays-web-security/pkg/config"
	. "github.com/BeamFoundry/rays-web-security/pkg/core"
)

type TestApiSecurityConfiguration struct {
	Configuration
}

func (this *TestApiSecurityConfiguration) ApiHttpSecurity(
	_ struct {
		FiberServer `Name:"api"`
	},
) *HttpSecurity {
	return (&HttpSecurityBuilder{}).
		AnyRequest().DenyAll().
		Basic().
		Build()
}

type TestApiController struct {
	Controller
	FiberServer `Name:"api"`
}

func (this *TestApiController) Ping(
	_ struct {
		RequestMapping `Path:"/ping" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	return ctx.SendString("pong")
}

type TestSimplePingMiddleware struct{}

func (this *TestSimplePingMiddleware) Handler() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		return ctx.SendString("filter-pong")
	}
}

type TestPassiveGlobalPathFilter struct {
	TestSimplePingMiddleware
	FiberPathFilter
}

type TestMappedApiPathFilter struct {
	TestSimplePingMiddleware
	FiberPathFilter
	FiberServer    `Name:"api"`
	RequestMapping `Path:"/health"`
}

type TestErrorSecurityFilterChain struct {
	Component
	Primary
	hasErr    Error
	initErr   Error
	hasResult bool
}

var _ SecurityFilterChain = &TestErrorSecurityFilterChain{}

func (this *TestErrorSecurityFilterChain) HasHttpSecurity(_ string) (bool, Error) {
	if this.hasErr != nil {
		return false, this.hasErr
	}
	return this.hasResult, nil
}

func (this *TestErrorSecurityFilterChain) Initialize(_ string, _ SecurityAppHandler) Error {
	return this.initErr
}

type TestFailingSecurityHandlerConfig struct {
	Configuration
}

//nolint:revive // Rays Configuration method requires anonymous annotation struct before context.Context
func (this *TestFailingSecurityHandlerConfig) FiberSecurityAppHandler(
	_ struct {
		Primary
	},
	ctx context.Context,
) (*FiberSecurityAppHandler, Error) {
	if ctx.Value(PrototypeContextProxyType) != nil {
		return nil, NewError("TestForgeError", "forge failed")
	}
	return &FiberSecurityAppHandler{}, nil
}

var _ = Describe("DefaultFiberAppProvider", func() {
	It("initializes SecurityFilterChain for a server with HttpSecurity and no FiberPathFilter without initializing primary", func() {
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{}, "rays.fiber.servers.api")

		AddBeamFor(&TestApiSecurityConfiguration{})
		AddBeamFor(&TestApiController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())

		rawProvider := GetBeamScopedInstance[*DefaultFiberAppProvider]()
		Expect(rawProvider.HasApp("api")).To(BeTrue())
		Expect(rawProvider.HasApp("primary")).To(BeFalse())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		apiApp, provideErr := appProvider.Provide(reflect.TypeFor[*TestApiController]())
		Expect(provideErr).NotTo(HaveOccurred())
		Expect(apiApp).NotTo(BeNil())

		req := httptest.NewRequest(http.MethodGet, "/ping", http.NoBody)
		resp, testErr := apiApp.Test(req)
		Expect(testErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnauthorized))
	})

	It("enables a server when an HttpSecurity with FiberServer is registered even without a controller", func() {
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{}, "rays.fiber.servers.api")

		AddBeamFor(&TestApiSecurityConfiguration{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())

		rawProvider := GetBeamScopedInstance[*DefaultFiberAppProvider]()
		Expect(rawProvider.HasApp("api")).To(BeTrue())
		Expect(rawProvider.HasApp("primary")).To(BeFalse())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		apiApp, provideErr := appProvider.Provide(reflect.TypeFor[*struct {
			FiberServer `Name:"api"`
		}]())
		Expect(provideErr).NotTo(HaveOccurred())
		Expect(apiApp).NotTo(BeNil())

		req := httptest.NewRequest(http.MethodGet, "/anything", http.NoBody)
		resp, testErr := apiApp.Test(req)
		Expect(testErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnauthorized))
	})

	It("enables a server when a FiberPathFilter with RequestMapping is registered without a controller", func() {
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{}, "rays.fiber.servers.api")

		AddBeamFor(&TestMappedApiPathFilter{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())

		rawProvider := GetBeamScopedInstance[*DefaultFiberAppProvider]()
		Expect(rawProvider.HasApp("api")).To(BeTrue())
		Expect(rawProvider.HasApp("primary")).To(BeFalse())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		apiApp, provideErr := appProvider.Provide(reflect.TypeFor[*TestMappedApiPathFilter]())
		Expect(provideErr).NotTo(HaveOccurred())
		Expect(apiApp).NotTo(BeNil())

		req := httptest.NewRequest(http.MethodGet, "/health", http.NoBody)
		resp, testErr := apiApp.Test(req)
		Expect(testErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusOK))
	})

	It("does not eagerly enable any server when only a global FiberPathFilter without RequestMapping is registered", func() {
		AddBeamFor(&TestPassiveGlobalPathFilter{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())

		rawProvider := GetBeamScopedInstance[*DefaultFiberAppProvider]()
		Expect(rawProvider.HasApp("primary")).To(BeFalse())
		Expect(HasRequestMappingPath(nil)).To(BeFalse())
	})

	It("returns an error from Provide when controllerType has an invalid FiberServer struct tag", func() {
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).To(Succeed())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestInvalidTagFiberServerComponent]())
		Expect(err).To(HaveOccurred())
		Expect(err.Name()).To(Equal("AnnotationTagError"))
		Expect(app).To(BeNil())
	})

	It("propagates HasHttpSecurity errors during PostConstruct", func() {
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{}, "rays.fiber.servers.api")

		AddBeamFor(&TestMappedApiPathFilter{})
		AddBeamFor(&TestErrorSecurityFilterChain{
			hasErr: NewError("TestHasSecurityError", "has security failed"),
		})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).To(HaveOccurred())
	})

	It("propagates SecurityFilterChain.Initialize errors from Provide", func() {
		AddBeamFor(&TestErrorSecurityFilterChain{
			hasResult: true,
			initErr:   NewError("TestInitSecurityError", "init security failed"),
		})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).To(Succeed())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(nil)
		Expect(err).To(HaveOccurred())
		Expect(err.Name()).To(Equal("TestInitSecurityError"))
		Expect(app).To(BeNil())
	})

	It("propagates FiberSecurityAppHandler forge errors from Provide", func() {
		AddBeamFor(&TestFailingSecurityHandlerConfig{})
		AddBeamFor(&TestErrorSecurityFilterChain{hasResult: true})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).To(Succeed())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(nil)
		Expect(err).To(HaveOccurred())
		Expect(err.Name()).To(Equal("TestForgeError"))
		Expect(app).To(BeNil())
	})
})

type TestDefaultFiberServerComponent struct {
	Component
	FiberServer
}

type TestNamedFiberServerComponent struct {
	Component
	FiberServer `Name:"api"`
}

type TestBlankTagFiberServerComponent struct {
	Component
	FiberServer `_:"admin"`
}

type TestEmptyNameFiberServerComponent struct {
	Component
	FiberServer `Name:""`
}

type TestConflictingServerComponent struct {
	Component
	FiberServer `Name:"api"`
	Server      `Name:"other"`
}

type TestInvalidTagFiberServerComponent struct {
	Component
	FiberServer `Unknown:"api"`
}

var _ = Describe("FiberServerEvaluator", func() {
	It("inherits Server annotation schema and evaluates FiberServer and parent Server attributes", func() {
		schema, err := DefaultTypeCache.Schema[FiberServer]()
		Expect(err).NotTo(HaveOccurred())
		Expect(schema.Properties).To(HaveLen(1))
		Expect(schema.Properties).To(HaveKey("Name"))
		Expect(schema.Properties["Name"].Aliases).To(ConsistOf("Server", "_"))

		AddBeamFor(&TestDefaultFiberServerComponent{})
		AddBeamFor(&TestNamedFiberServerComponent{})
		AddBeamFor(&TestBlankTagFiberServerComponent{})
		AddBeamFor(&TestEmptyNameFiberServerComponent{})

		Expect(GetContainer().Initialize()).To(Succeed())

		defaultBeam := GetBeam[*TestDefaultFiberServerComponent]()
		Expect(defaultBeam.Attributes()).To(HaveKeyWithValue("FiberServer", "primary"))
		Expect(defaultBeam.Attributes()).To(HaveKeyWithValue("Server", "rays.fiber.primary"))

		namedBeam := GetBeam[*TestNamedFiberServerComponent]()
		Expect(namedBeam.Attributes()).To(HaveKeyWithValue("FiberServer", "api"))
		Expect(namedBeam.Attributes()).To(HaveKeyWithValue("Server", "rays.fiber.api"))

		blankBeam := GetBeam[*TestBlankTagFiberServerComponent]()
		Expect(blankBeam.Attributes()).To(HaveKeyWithValue("FiberServer", "admin"))
		Expect(blankBeam.Attributes()).To(HaveKeyWithValue("Server", "rays.fiber.admin"))

		emptyBeam := GetBeam[*TestEmptyNameFiberServerComponent]()
		Expect(emptyBeam.Attributes()).To(HaveKeyWithValue("FiberServer", "primary"))
		Expect(emptyBeam.Attributes()).To(HaveKeyWithValue("Server", "rays.fiber.primary"))
	})

	It("rejects invalid FiberServer struct tags and conflicting FiberServer + Server annotations", func() {
		_, err := GetContainer().AddBeamFor(&TestInvalidTagFiberServerComponent{})
		Expect(err).To(HaveOccurred())
		Expect(err.Name()).To(Equal("AnnotationTagError"))

		_, err = GetContainer().AddBeamFor(&TestConflictingServerComponent{})
		Expect(err).To(HaveOccurred())
		Expect(err.Name()).To(Equal("BeamAttributeConflict"))
	})
})
