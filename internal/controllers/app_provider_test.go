package controllers_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"syscall"
	"time"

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

type TestLegacyServerPathFilter struct {
	TestSimplePingMiddleware
	FiberPathFilter
	Server `Name:"api"`
}

type TestLegacyServerFiberConfig struct {
	Component
	Server `Name:"api"`
}

var _ FiberConfig = &TestLegacyServerFiberConfig{}

func (this *TestLegacyServerFiberConfig) FiberConfig(_ *fiber.Config) {}

type TestLegacyServerFiberListenConfig struct {
	Component
	Server `Name:"api"`
}

var _ FiberListenConfig = &TestLegacyServerFiberListenConfig{}

func (this *TestLegacyServerFiberListenConfig) FiberListenConfig(_ *fiber.ListenConfig) {}

type TestLegacyServerController struct {
	Controller
	Server `Name:"api"`
}

type TestShutdownListenConfig struct {
	Component
	FiberServer `Name:"api"`
	timeout     time.Duration
}

var _ FiberListenConfig = &TestShutdownListenConfig{}

func (this *TestShutdownListenConfig) FiberListenConfig(cfg *fiber.ListenConfig) {
	cfg.DisableStartupMessage = true
	cfg.ShutdownTimeout = this.timeout
}

type TestSecondShutdownListenConfig struct {
	Component
	FiberServer `Name:"admin"`
	timeout     time.Duration
}

var _ FiberListenConfig = &TestSecondShutdownListenConfig{}

func (this *TestSecondShutdownListenConfig) FiberListenConfig(cfg *fiber.ListenConfig) {
	cfg.DisableStartupMessage = true
	cfg.ShutdownTimeout = this.timeout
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

	It("rejects legacy bare Server annotations on FiberPathFilter", func() {
		AddBeamFor(&TestLegacyServerPathFilter{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).To(HaveOccurred())
		Expect(err.Name()).To(Equal("LegacyServerAttribute"))
	})

	It("rejects legacy bare Server annotations on FiberConfig", func() {
		AddBeamFor(&TestLegacyServerFiberConfig{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).To(HaveOccurred())
		Expect(err.Name()).To(Equal("LegacyServerAttribute"))
	})

	It("rejects legacy bare Server annotations on FiberListenConfig", func() {
		AddBeamFor(&TestLegacyServerFiberListenConfig{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).To(HaveOccurred())
		Expect(err.Name()).To(Equal("LegacyServerAttribute"))
	})

	It("rejects legacy bare Server annotations on FiberController via Provide", func() {
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).To(Succeed())
		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, provideErr := appProvider.Provide(reflect.TypeFor[*TestLegacyServerController]())
		Expect(provideErr).To(HaveOccurred())
		Expect(provideErr.Name()).To(Equal("LegacyServerAttribute"))
		Expect(app).To(BeNil())
	})

	It("falls back to defaultShutdownTimeout when Shutdown is called before Run with zero timeout", func() {
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{}, "rays.fiber.servers.api")
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).To(Succeed())
		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		_, err := appProvider.Provide(reflect.TypeFor[*TestApiController]())
		Expect(err).NotTo(HaveOccurred())
		Expect(appProvider.Shutdown()).To(Succeed())
	})

	It("calls unbounded app.Shutdown when shutdownTimeout is negative", func() {
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{
			"listener": map[string]any{"shutdownTimeout": "-1s"},
		}, "rays.fiber.servers.api")
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).To(Succeed())
		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		_, err := appProvider.Provide(reflect.TypeFor[*TestApiController]())
		Expect(err).NotTo(HaveOccurred())
		Expect(appProvider.Shutdown()).To(Succeed())
	})

	It("honors positive shutdownTimeout from FiberListenConfig recorded in Run and returns drain deadline errors", func() {
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{
			"address": "127.0.0.1:0",
		}, "rays.fiber.servers.api")
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{
			"address": "127.0.0.1:0",
		}, "rays.fiber.servers.admin")
		AddBeamFor(&TestShutdownListenConfig{timeout: 50 * time.Millisecond})
		AddBeamFor(&TestSecondShutdownListenConfig{timeout: 50 * time.Millisecond})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).To(Succeed())
		rawProvider := GetBeamScopedInstance[*DefaultFiberAppProvider]()
		apiApp, err := rawProvider.Provide(reflect.TypeFor[*TestApiController]())
		Expect(err).NotTo(HaveOccurred())
		adminApp, err := rawProvider.Provide(reflect.TypeFor[*struct {
			FiberServer `Name:"admin"`
		}]())
		Expect(err).NotTo(HaveOccurred())

		release := make(chan struct{})
		defer close(release)
		listenAddr := make(chan string, 2)
		started := make(chan struct{}, 2)
		for _, app := range []*fiber.App{apiApp, adminApp} {
			app.Get("/slow", func(ctx fiber.Ctx) error {
				started <- struct{}{}
				<-release
				return ctx.SendString("done")
			})
			app.Hooks().OnListen(func(data fiber.ListenData) error {
				listenAddr <- "http://" + data.Host + ":" + data.Port + "/slow"
				return nil
			})
		}

		var wg sync.WaitGroup
		rawProvider.Run(&wg)
		for range 2 {
			var url string
			Eventually(listenAddr).Should(Receive(&url))
			go func(target string) {
				defer GinkgoRecover()
				req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodGet, target, http.NoBody)
				Expect(reqErr).NotTo(HaveOccurred())
				resp, doErr := http.DefaultClient.Do(req)
				if resp != nil {
					Expect(resp.Body.Close()).To(Succeed())
				}
				_ = doErr
			}(url)
		}
		Eventually(started).Should(Receive())
		Eventually(started).Should(Receive())
		start := time.Now()
		shutdownErr := rawProvider.Shutdown()
		Expect(shutdownErr).To(HaveOccurred())
		Expect(errors.Is(shutdownErr, context.DeadlineExceeded)).To(BeTrue())
		Expect(time.Since(start)).To(BeNumerically("<", 500*time.Millisecond))
		wg.Wait()
	})

	It("contains shutdown-hook panics per app and still stops both the panicking app and its peer", func() {
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{
			"address": "127.0.0.1:0",
		}, "rays.fiber.servers.api")
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{
			"address": "127.0.0.1:0",
		}, "rays.fiber.servers.admin")
		AddBeamFor(&TestShutdownListenConfig{timeout: 50 * time.Millisecond})
		AddBeamFor(&TestSecondShutdownListenConfig{timeout: 50 * time.Millisecond})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).To(Succeed())
		rawProvider := GetBeamScopedInstance[*DefaultFiberAppProvider]()
		apiApp, err := rawProvider.Provide(reflect.TypeFor[*TestApiController]())
		Expect(err).NotTo(HaveOccurred())
		adminApp, err := rawProvider.Provide(reflect.TypeFor[*struct {
			FiberServer `Name:"admin"`
		}]())
		Expect(err).NotTo(HaveOccurred())

		release := make(chan struct{})
		defer close(release)
		slowStarted := make(chan struct{}, 1)
		apiApp.Get("/slow", func(ctx fiber.Ctx) error {
			slowStarted <- struct{}{}
			<-release
			return ctx.SendString("done")
		})

		apiHookCalled := 0
		adminHookCalled := 0
		apiAddrCh := make(chan string, 1)
		adminAddrCh := make(chan string, 1)
		apiApp.Get("/ok", func(ctx fiber.Ctx) error { return ctx.SendString("ok") })
		adminApp.Get("/ok", func(ctx fiber.Ctx) error { return ctx.SendString("ok") })
		apiApp.Hooks().OnListen(func(data fiber.ListenData) error {
			apiAddrCh <- "http://" + data.Host + ":" + data.Port
			return nil
		})
		adminApp.Hooks().OnListen(func(data fiber.ListenData) error {
			adminAddrCh <- "http://" + data.Host + ":" + data.Port
			return nil
		})
		apiApp.Hooks().OnPreShutdown(func() error {
			apiHookCalled++
			panic("boom")
		})
		adminApp.Hooks().OnPreShutdown(func() error {
			adminHookCalled++
			return nil
		})

		var wg sync.WaitGroup
		rawProvider.Run(&wg)

		var apiBase, adminBase string
		Eventually(apiAddrCh).Should(Receive(&apiBase))
		Eventually(adminAddrCh).Should(Receive(&adminBase))

		getOK := func(base string) (int, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, base+"/ok", http.NoBody)
			if reqErr != nil {
				return 0, fmt.Errorf("build request for %s: %w", base, reqErr)
			}
			req.Close = true
			resp, doErr := http.DefaultClient.Do(req)
			status := 0
			if resp != nil {
				status = resp.StatusCode
				Expect(resp.Body.Close()).To(Succeed())
			}
			if doErr != nil {
				return status, fmt.Errorf("probe %s: %w", base, doErr)
			}
			return status, nil
		}
		Eventually(func() bool {
			status, okErr := getOK(apiBase)
			return okErr == nil && status == http.StatusOK
		}).Should(BeTrue())
		Eventually(func() bool {
			status, okErr := getOK(adminBase)
			return okErr == nil && status == http.StatusOK
		}).Should(BeTrue())

		// Hold an in-flight request on the panicking app so fallback drain also hits the deadline.
		go func() {
			defer GinkgoRecover()
			req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodGet, apiBase+"/slow", http.NoBody)
			Expect(reqErr).NotTo(HaveOccurred())
			resp, doErr := http.DefaultClient.Do(req)
			if resp != nil {
				Expect(resp.Body.Close()).To(Succeed())
			}
			_ = doErr
		}()
		Eventually(slowStarted).Should(Receive())

		start := time.Now()
		shutdownErr := rawProvider.Shutdown()
		Expect(shutdownErr).To(HaveOccurred())
		Expect(shutdownErr.Name()).To(Equal("PanicError"))
		Expect(time.Since(start)).To(BeNumerically("<", 500*time.Millisecond))
		Expect(apiHookCalled).To(Equal(1))
		Expect(adminHookCalled).To(Equal(1))
		_, apiErr := getOK(apiBase)
		Expect(errors.Is(apiErr, syscall.ECONNREFUSED)).To(BeTrue())
		_, adminErr := getOK(adminBase)
		Expect(errors.Is(adminErr, syscall.ECONNREFUSED)).To(BeTrue())
		wg.Wait()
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
