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
