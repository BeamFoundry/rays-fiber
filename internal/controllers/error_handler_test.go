package controllers_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	_ "github.com/BeamFoundry/rays"
	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/testing"
	. "github.com/BeamFoundry/rays/pkg/web"

	_ "github.com/BeamFoundry/rays-fiber"
	. "github.com/BeamFoundry/rays-fiber/pkg/core"
)

type TestGlobalErrorFiberConfig struct {
	Component
}

func (this *TestGlobalErrorFiberConfig) FiberConfig(config *fiber.Config) {
	config.ErrorHandler = func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "global")
		return ctx.Status(fiber.StatusTeapot).SendString("global:" + err.Error())
	}
}

var _ FiberConfig = &TestGlobalErrorFiberConfig{}

type TestApiErrorFiberConfig struct {
	Component
	Server `Name:"api"`
}

func (this *TestApiErrorFiberConfig) FiberConfig(config *fiber.Config) {
	config.ErrorHandler = func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "api-global")
		return ctx.Status(fiber.StatusBadGateway).SendString("api-global:" + err.Error())
	}
}

var _ FiberConfig = &TestApiErrorFiberConfig{}

type TestFailingMiddleware struct{}

func (this *TestFailingMiddleware) Handler() fiber.Handler {
	return func(_ fiber.Ctx) error {
		return errors.New("middleware boom")
	}
}

type TestLoggerMiddleware struct{}

func (this *TestLoggerMiddleware) Handler() fiber.Handler {
	return logger.New(logger.Config{
		Stream: io.Discard,
	})
}

type TestLoggerPathFilter struct {
	TestLoggerMiddleware
	FiberPathFilter
}

type TestErrorHandlerControllerA struct {
	FiberController
	RequestMapping `Path:"/err-a"`
}

func (this *TestErrorHandlerControllerA) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "controller-a")
		return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrlA:" + err.Error())
	}
}

func (this *TestErrorHandlerControllerA) Fail(
	_ struct {
		RequestMapping `Path:"/fail" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("boom-a")
}

func (this *TestErrorHandlerControllerA) FailFromMiddleware(
	_ struct {
		TestFailingMiddleware
		RequestMapping `Path:"/mw-fail" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	return ctx.SendString("unreachable")
}

var _ FiberErrorHandler = &TestErrorHandlerControllerA{}

type TestErrorHandlerControllerB struct {
	FiberController
}

func (this *TestErrorHandlerControllerB) ErrorHandler() func(ctx fiber.Ctx, err error) error {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "controller-b")
		return ctx.Status(fiber.StatusConflict).SendString("ctrlB:" + err.Error())
	}
}

func (this *TestErrorHandlerControllerB) Fail(
	_ struct {
		RequestMapping `Path:"/err-a/sub-b" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("boom-b")
}

var _ FiberErrorHandler = &TestErrorHandlerControllerB{}

type TestNoErrorHandlerController struct {
	FiberController
	RequestMapping `Path:"/err-a"`
}

func (this *TestNoErrorHandlerController) Fail(
	_ struct {
		RequestMapping `Path:"/fallback" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("boom-fallback")
}

type TestNilErrorHandlerController struct {
	FiberController
	RequestMapping `Path:"/err-nil"`
}

func (this *TestNilErrorHandlerController) ErrorHandler() fiber.ErrorHandler {
	return nil
}

func (this *TestNilErrorHandlerController) Fail(
	_ struct {
		RequestMapping `Path:"/fail" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("boom-nil")
}

var _ FiberErrorHandler = &TestNilErrorHandlerController{}

type TestNoMethodErrorHandlerController struct {
	TestFailingMiddleware
	FiberController
	RequestMapping `Path:"/err-nomethod"`
}

func (this *TestNoMethodErrorHandlerController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "nomethod")
		return ctx.Status(fiber.StatusServiceUnavailable).SendString("nomethod:" + err.Error())
	}
}

var _ FiberErrorHandler = &TestNoMethodErrorHandlerController{}

type TestScopedMiddleware struct{}

func (this *TestScopedMiddleware) Handler() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		ctx.Set("X-Scoped-MW", "ran")
		if ctx.Query("preFail") == "1" {
			return errors.New("pre-next boom")
		}
		if err := ctx.Next(); err != nil {
			return err
		}
		if ctx.Query("postFail") == "1" {
			return errors.New("post-next boom")
		}
		return nil
	}
}

type TestScopedNoMethodController struct {
	TestScopedMiddleware
	FiberController
	RequestMapping `Path:"/scoped"`
}

func (this *TestScopedNoMethodController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "scoped-nomethod")
		return ctx.Status(fiber.StatusServiceUnavailable).SendString("scoped:" + err.Error())
	}
}

var _ FiberErrorHandler = &TestScopedNoMethodController{}

type TestEmptyNoMethodController struct {
	FiberController
	RequestMapping `Path:"/empty-nomethod"`
}

func (this *TestEmptyNoMethodController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "empty-nomethod")
		return ctx.Status(fiber.StatusServiceUnavailable).SendString("empty:" + err.Error())
	}
}

var _ FiberErrorHandler = &TestEmptyNoMethodController{}

type TestScopedDownstreamOwnHandlerController struct {
	FiberController
	RequestMapping `Path:"/scoped"`
}

func (this *TestScopedDownstreamOwnHandlerController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "downstream-own")
		return ctx.Status(fiber.StatusForbidden).SendString("downstreamOwn:" + err.Error())
	}
}

func (this *TestScopedDownstreamOwnHandlerController) Fail(
	_ struct {
		RequestMapping `Path:"/downstream-own" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("downstream-own-boom")
}

var _ FiberErrorHandler = &TestScopedDownstreamOwnHandlerController{}

type TestApiErrorHandlerController struct {
	FiberController
	Server         `Name:"api"`
	RequestMapping `Path:"/api-err"`
}

func (this *TestApiErrorHandlerController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "api-ctrl")
		return ctx.Status(fiber.StatusBadRequest).SendString("apiCtrl:" + err.Error())
	}
}

func (this *TestApiErrorHandlerController) Fail(
	_ struct {
		RequestMapping `Path:"/fail" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("api-boom")
}

var _ FiberErrorHandler = &TestApiErrorHandlerController{}

type TestApiFallbackController struct {
	FiberController
	Server         `Name:"api"`
	RequestMapping `Path:"/api-fallback"`
}

func (this *TestApiFallbackController) Fail(
	_ struct {
		RequestMapping `Path:"/fail" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("api-fallback-boom")
}

var _ = Describe("FiberErrorHandler", func() {
	doGet := func(app *fiber.App, path string) (*http.Response, string) {
		req := httptest.NewRequest(http.MethodGet, path, http.NoBody)
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		return resp, string(body)
	}

	It("uses per-controller ErrorHandler and falls back to fiber.DefaultErrorHandler when no FiberConfig ErrorHandler is set", func() {
		AddBeamFor(&TestLoggerPathFilter{})
		AddBeamFor(&TestErrorHandlerControllerA{})
		AddBeamFor(&TestErrorHandlerControllerB{})
		AddBeamFor(&TestNoErrorHandlerController{})
		AddBeamFor(&TestNilErrorHandlerController{})
		AddBeamFor(&TestNoMethodErrorHandlerController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestErrorHandlerControllerA]())
		Expect(err).NotTo(HaveOccurred())

		resp, body := doGet(app, "/err-a/fail")
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(body).To(Equal("ctrlA:boom-a"))

		resp, body = doGet(app, "/err-a/mw-fail")
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(body).To(Equal("ctrlA:middleware boom"))

		resp, body = doGet(app, "/err-a/sub-b")
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(body).To(Equal("ctrlB:boom-b"))

		resp, body = doGet(app, "/err-a/fallback")
		Expect(resp.StatusCode).To(Equal(fiber.StatusInternalServerError))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())
		Expect(body).To(Equal("boom-fallback"))

		resp, body = doGet(app, "/err-nil/fail")
		Expect(resp.StatusCode).To(Equal(fiber.StatusInternalServerError))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())
		Expect(body).To(Equal("boom-nil"))

		resp, body = doGet(app, "/err-nomethod")
		Expect(resp.StatusCode).To(Equal(fiber.StatusServiceUnavailable))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("nomethod"))
		Expect(body).To(Equal("nomethod:middleware boom"))

		resp, _ = doGet(app, "/does-not-exist")
		Expect(resp.StatusCode).To(Equal(fiber.StatusNotFound))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())
	})

	It("uses per-controller ErrorHandler and falls back to FiberConfig ErrorHandler when defined", func() {
		AddBeamFor(&TestGlobalErrorFiberConfig{})
		AddBeamFor(&TestErrorHandlerControllerA{})
		AddBeamFor(&TestNoErrorHandlerController{})
		AddBeamFor(&TestNilErrorHandlerController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestErrorHandlerControllerA]())
		Expect(err).NotTo(HaveOccurred())

		resp, body := doGet(app, "/err-a/fail")
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(body).To(Equal("ctrlA:boom-a"))

		resp, body = doGet(app, "/err-a/fallback")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:boom-fallback"))

		resp, body = doGet(app, "/err-nil/fail")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:boom-nil"))

		resp, _ = doGet(app, "/does-not-exist")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
	})

	It("scopes methodless controller ErrorHandler strictly to its own middleware errors", func() {
		AddBeamFor(&TestGlobalErrorFiberConfig{})
		AddBeamFor(&TestScopedNoMethodController{})
		AddBeamFor(&TestEmptyNoMethodController{})
		AddBeamFor(&TestScopedDownstreamOwnHandlerController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestScopedNoMethodController]())
		Expect(err).NotTo(HaveOccurred())

		// Mount downstream routes after Initialize so TestScopedNoMethodController's
		// router.Use("/scoped", ...) deterministically runs before them.
		app.Get("/scoped/ok", func(ctx fiber.Ctx) error {
			return ctx.SendString("ok")
		})
		app.Get("/scoped/downstream-fallback", func(_ fiber.Ctx) error {
			return errors.New("downstream-fallback-boom")
		})

		// Middleware fails before ctx.Next() -> methodless controller's ErrorHandler handles it
		resp, body := doGet(app, "/scoped/ok?preFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusServiceUnavailable))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("scoped-nomethod"))
		Expect(body).To(Equal("scoped:pre-next boom"))

		// Middleware succeeds and downstream succeeds -> normal 200 OK
		resp, body = doGet(app, "/scoped/ok")
		Expect(resp.StatusCode).To(Equal(fiber.StatusOK))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())
		Expect(body).To(Equal("ok"))

		// Middleware fails after ctx.Next() succeeds -> methodless controller's ErrorHandler handles it
		resp, body = doGet(app, "/scoped/ok?postFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusServiceUnavailable))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("scoped-nomethod"))
		Expect(body).To(Equal("scoped:post-next boom"))

		// Unmatched route under methodless controller prefix -> server/default fallback, NOT methodless handler
		resp, _ = doGet(app, "/scoped/unmatched")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))

		// Later route without its own handler -> server/default fallback, NOT methodless handler
		resp, body = doGet(app, "/scoped/downstream-fallback")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:downstream-fallback-boom"))

		// Later controller with its own non-nil handler -> later controller's handler takes precedence
		resp, body = doGet(app, "/scoped/downstream-own")
		Expect(resp.StatusCode).To(Equal(fiber.StatusForbidden))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("downstream-own"))
		Expect(body).To(Equal("downstreamOwn:downstream-own-boom"))

		// Methodless controller with no middleware at all -> does not hijack ErrNotFound
		resp, _ = doGet(app, "/empty-nomethod/unmatched")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
	})

	It("preserves fiber.DefaultErrorHandler for unmatched and downstream routes behind a methodless controller", func() {
		AddBeamFor(&TestScopedNoMethodController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestScopedNoMethodController]())
		Expect(err).NotTo(HaveOccurred())

		app.Get("/scoped/downstream-default", func(_ fiber.Ctx) error {
			return errors.New("downstream-default-boom")
		})

		resp, _ := doGet(app, "/scoped/unmatched")
		Expect(resp.StatusCode).To(Equal(fiber.StatusNotFound))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())

		resp, body := doGet(app, "/scoped/downstream-default")
		Expect(resp.StatusCode).To(Equal(fiber.StatusInternalServerError))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())
		Expect(body).To(Equal("downstream-default-boom"))
	})

	It("supports per-controller ErrorHandler on secondary servers with FiberConfig fallback", func() {
		//nolint:errcheck // Not tested
		GetContainer().LoadConfigAt(map[string]any{}, "rays.fiber.servers.api")

		AddBeamFor(&TestApiErrorFiberConfig{})
		AddBeamFor(&TestApiErrorHandlerController{})
		AddBeamFor(&TestApiFallbackController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		apiApp, err := appProvider.Provide(reflect.TypeFor[*TestApiErrorHandlerController]())
		Expect(err).NotTo(HaveOccurred())

		resp, body := doGet(apiApp, "/api-err/fail")
		Expect(resp.StatusCode).To(Equal(fiber.StatusBadRequest))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("api-ctrl"))
		Expect(body).To(Equal("apiCtrl:api-boom"))

		resp, body = doGet(apiApp, "/api-fallback/fail")
		Expect(resp.StatusCode).To(Equal(fiber.StatusBadGateway))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("api-global"))
		Expect(body).To(Equal("api-global:api-fallback-boom"))
	})
})
