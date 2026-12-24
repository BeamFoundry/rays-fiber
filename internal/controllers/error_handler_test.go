package controllers_test

import (
	"context"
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
	. "github.com/BeamFoundry/rays-fiber/internal/controllers"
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
	FiberServer `Name:"api"`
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
	return func(ctx fiber.Ctx) (retErr error) {
		ctx.Set("X-Scoped-MW", "ran")
		defer func() {
			if r := recover(); r != nil {
				retErr = errors.New("recovered panic")
			}
		}()
		if ctx.Query("preFail") == "1" {
			return errors.New("pre-next boom")
		}
		if ctx.Query("prePanic") == "1" {
			panic("pre-next panic")
		}
		if err := ctx.Next(); err != nil {
			if ctx.Query("replaceErr") == "1" {
				return errors.New("replaced downstream err")
			}
			return err
		}
		if ctx.Query("postFail") == "1" {
			return errors.New("post-next boom")
		}
		if ctx.Query("postPanic") == "1" {
			panic("post-next panic")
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

type TestScopedDownstreamFallbackController struct {
	FiberController
	RequestMapping `Path:"/scoped"`
}

func (this *TestScopedDownstreamFallbackController) Ok(
	_ struct {
		RequestMapping `Path:"/ok" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	return ctx.SendString("ok")
}

func (this *TestScopedDownstreamFallbackController) Fail(
	_ struct {
		RequestMapping `Path:"/downstream-fallback" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("downstream-fallback-boom")
}

func (this *TestScopedDownstreamFallbackController) Panic(
	_ struct {
		RequestMapping `Path:"/downstream-panic" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	panic("downstream-panic")
}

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

func (this *TestScopedDownstreamOwnHandlerController) Panic(
	_ struct {
		RequestMapping `Path:"/downstream-own-panic" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	panic("downstream-own-panic")
}

var _ FiberErrorHandler = &TestScopedDownstreamOwnHandlerController{}

type TestPostNextLoggerMiddleware struct{}

func (this *TestPostNextLoggerMiddleware) Handler() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if err := ctx.Next(); err != nil {
			return err
		}
		if ctx.Query("loggerFail") == "1" {
			return errors.New("logger-write-failed")
		}
		return nil
	}
}

type TestPostNextLoggerPathFilter struct {
	TestPostNextLoggerMiddleware
	FiberPathFilter
}

type TestRouteReturnNilController struct {
	FiberController
	RequestMapping `Path:"/route-nil"`
}

func (this *TestRouteReturnNilController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "route-nil-ctrl")
		return ctx.Status(fiber.StatusUnprocessableEntity).SendString("routeNil:" + err.Error())
	}
}

func (this *TestRouteReturnNilController) Ok(
	_ struct {
		RequestMapping `Path:"/ok" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	return ctx.SendString("ok")
}

func (this *TestRouteReturnNilController) Fail(
	_ struct {
		RequestMapping `Path:"/fail" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("route-own-boom")
}

var _ FiberErrorHandler = &TestRouteReturnNilController{}

type TestChainedEarlierController struct {
	FiberController
	RequestMapping `Path:"/chain"`
}

func (this *TestChainedEarlierController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "chain-earlier")
		return ctx.Status(fiber.StatusPaymentRequired).SendString("earlier:" + err.Error())
	}
}

func (this *TestChainedEarlierController) PassThrough(
	_ struct {
		RequestMapping `Path:"/*" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	ctx.Set("X-Chain-Earlier", "ran")
	if ctx.Query("earlierPreFail") == "1" {
		return errors.New("earlier-pre-boom")
	}
	if err := ctx.Next(); err != nil {
		if ctx.Query("earlierReplace") == "1" {
			return errors.New("earlier-replaced-boom")
		}
		return err
	}
	if ctx.Query("earlierPostFail") == "1" {
		return errors.New("earlier-post-boom")
	}
	return nil
}

var _ FiberErrorHandler = &TestChainedEarlierController{}

type TestChainedLaterFallbackController struct {
	FiberController
	RequestMapping `Path:"/chain"`
}

func (this *TestChainedLaterFallbackController) Ok(
	_ struct {
		RequestMapping `Path:"/ok" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	return ctx.SendString("chain-ok")
}

func (this *TestChainedLaterFallbackController) Fail(
	_ struct {
		RequestMapping `Path:"/fallback" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("later-fallback-boom")
}

type TestChainedLaterOwnHandlerController struct {
	FiberController
	RequestMapping `Path:"/chain"`
}

func (this *TestChainedLaterOwnHandlerController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "chain-later")
		return ctx.Status(fiber.StatusNotAcceptable).SendString("later:" + err.Error())
	}
}

func (this *TestChainedLaterOwnHandlerController) Fail(
	_ struct {
		RequestMapping `Path:"/own" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("later-own-boom")
}

var _ FiberErrorHandler = &TestChainedLaterOwnHandlerController{}

type TestApiErrorHandlerController struct {
	FiberController
	FiberServer    `Name:"api"`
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
	FiberServer    `Name:"api"`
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

type TestVoidOuterMiddleware struct{}

func (this *TestVoidOuterMiddleware) Handler() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if err := ctx.Next(); err != nil {
			return err
		}
		if ctx.Query("outerFail") == "1" {
			return errors.New("void-outer-boom")
		}
		return nil
	}
}

type TestVoidErrorHandlerController struct {
	TestVoidOuterMiddleware
	FiberController
	RequestMapping `Path:"/void-err"`
}

func (this *TestVoidErrorHandlerController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "void-ctrl")
		return ctx.Status(fiber.StatusUnprocessableEntity).SendString("voidCtrl:" + err.Error())
	}
}

func (this *TestVoidErrorHandlerController) Ok(
	_ struct {
		RequestMapping `Path:"/ok" Method:"GET"`
	},
	ctx fiber.Ctx,
) {
	//nolint:errcheck // Testing void handler
	ctx.SendString("void-ok")
}

func (this *TestVoidErrorHandlerController) RecoverDownstream(
	_ struct {
		RequestMapping `Path:"/recover" Method:"GET"`
	},
	ctx fiber.Ctx,
) {
	defer func() {
		if r := recover(); r != nil {
			//nolint:errcheck // Testing void handler recovery
			ctx.SendString("void-recovered")
		}
	}()
	//nolint:errcheck // Testing void handler calling Next
	_ = ctx.Next()
}

var _ FiberErrorHandler = &TestVoidErrorHandlerController{}

type TestVoidDownstreamPanicController struct {
	FiberController
	RequestMapping `Path:"/void-err"`
}

func (this *TestVoidDownstreamPanicController) Panic(
	_ struct {
		RequestMapping `Path:"/recover" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	panic("void-downstream-panic")
}

type TestExpressNextVoidController struct {
	TestVoidOuterMiddleware
	FiberController
	RequestMapping `Path:"/express-next"`
}

func (this *TestExpressNextVoidController) ErrorHandler() fiber.ErrorHandler {
	return func(ctx fiber.Ctx, err error) error {
		ctx.Set("X-Error-Source", "express-ctrl")
		return ctx.Status(fiber.StatusUnprocessableEntity).SendString("expressCtrl:" + err.Error())
	}
}

func (this *TestExpressNextVoidController) PassThrough(
	_ struct {
		RequestMapping `Path:"/*" Method:"GET"`
	},
	_ fiber.Req, res fiber.Res, next func() error,
) {
	defer func() {
		if r := recover(); r != nil {
			//nolint:errcheck // Testing express void handler recovery
			res.SendString("express-recovered")
		}
	}()
	//nolint:errcheck // Testing express void handler next propagation
	_ = next()
}

var _ FiberErrorHandler = &TestExpressNextVoidController{}

type TestExpressNextDownstreamController struct {
	FiberController
	RequestMapping `Path:"/express-next"`
}

func (this *TestExpressNextDownstreamController) Ok(
	_ struct {
		RequestMapping `Path:"/ok" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	return ctx.SendString("express-downstream-ok")
}

func (this *TestExpressNextDownstreamController) Fail(
	_ struct {
		RequestMapping `Path:"/fail" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	return errors.New("express-downstream-boom")
}

func (this *TestExpressNextDownstreamController) Panic(
	_ struct {
		RequestMapping `Path:"/panic" Method:"GET"`
	},
	_ fiber.Ctx,
) error {
	panic("express-downstream-panic")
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

	registerController := func(ctrl any) {
		parent, children, err := (&FiberControllerBeamProvider{}).ProvideBeam(reflect.TypeOf(ctrl), GetContainer())
		Expect(err).NotTo(HaveOccurred())
		Expect(GetContainer().Register(parent)).NotTo(HaveOccurred())
		parentInst := GetContainer().GetBeamDefaultInstance(parent)
		Expect(parentInst.Create(context.Background())).NotTo(HaveOccurred())
		Expect(parentInst.Inject()).NotTo(HaveOccurred())
		Expect(parentInst.Initialize()).NotTo(HaveOccurred())
		for _, child := range children {
			Expect(GetContainer().Register(child)).NotTo(HaveOccurred())
			childInst := GetContainer().GetBeamDefaultInstance(child)
			Expect(childInst.Create(context.Background())).NotTo(HaveOccurred())
			Expect(childInst.Inject()).NotTo(HaveOccurred())
			Expect(childInst.Initialize()).NotTo(HaveOccurred())
		}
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

	It("restores prior error handler when a controller route returns nil so upstream post-Next errors hit server fallback", func() {
		AddBeamFor(&TestGlobalErrorFiberConfig{})
		AddBeamFor(&TestPostNextLoggerPathFilter{})
		AddBeamFor(&TestRouteReturnNilController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestRouteReturnNilController]())
		Expect(err).NotTo(HaveOccurred())

		// Route returns nil, upstream logger/filter then fails -> server fallback handles it
		resp, body := doGet(app, "/route-nil/ok?loggerFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:logger-write-failed"))

		// Route itself fails -> controller's own ErrorHandler handles it
		resp, body = doGet(app, "/route-nil/fail?loggerFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("route-nil-ctrl"))
		Expect(body).To(Equal("routeNil:route-own-boom"))
	})

	It("scopes methodless controller ErrorHandler strictly to its own middleware and recovery errors", func() {
		AddBeamFor(&TestGlobalErrorFiberConfig{})
		AddBeamFor(&TestScopedNoMethodController{})
		AddBeamFor(&TestEmptyNoMethodController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		// Register downstream controllers after Initialize so TestScopedNoMethodController's
		// router.Use("/scoped", ...) deterministically runs before them.
		registerController(&TestScopedDownstreamFallbackController{})
		registerController(&TestScopedDownstreamOwnHandlerController{})

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestScopedNoMethodController]())
		Expect(err).NotTo(HaveOccurred())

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

		// Middleware panics before ctx.Next() (converted to error) -> methodless controller's ErrorHandler handles it
		resp, body = doGet(app, "/scoped/ok?prePanic=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusServiceUnavailable))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("scoped-nomethod"))
		Expect(body).To(Equal("scoped:recovered panic"))

		// Middleware panics after ctx.Next() succeeds (converted to error) -> methodless controller's ErrorHandler handles it
		resp, body = doGet(app, "/scoped/ok?postPanic=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusServiceUnavailable))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("scoped-nomethod"))
		Expect(body).To(Equal("scoped:recovered panic"))

		// Downstream controller without its own handler panics -> preserves server fallback, NOT methodless handler
		resp, body = doGet(app, "/scoped/downstream-panic")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:recovered panic"))

		// Downstream controller with its own handler panics -> preserves downstream controller's ErrorHandler
		resp, body = doGet(app, "/scoped/downstream-own-panic")
		Expect(resp.StatusCode).To(Equal(fiber.StatusForbidden))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("downstream-own"))
		Expect(body).To(Equal("downstreamOwn:recovered panic"))

		// Downstream fails and methodless middleware replaces it with its own error -> methodless controller's ErrorHandler handles it
		resp, body = doGet(app, "/scoped/downstream-fallback?replaceErr=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusServiceUnavailable))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("scoped-nomethod"))
		Expect(body).To(Equal("scoped:replaced downstream err"))

		// Unmatched route under methodless controller prefix -> server/default fallback, NOT methodless handler
		resp, _ = doGet(app, "/scoped/unmatched")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))

		// Later controller without its own handler -> server/default fallback, NOT methodless handler
		resp, body = doGet(app, "/scoped/downstream-fallback")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:downstream-fallback-boom"))

		// Later controller with its own non-nil handler -> request traverses both and later controller's handler takes precedence
		resp, body = doGet(app, "/scoped/downstream-own")
		Expect(resp.StatusCode).To(Equal(fiber.StatusForbidden))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("downstream-own"))
		Expect(body).To(Equal("downstreamOwn:downstream-own-boom"))

		// Methodless controller with no middleware at all -> does not hijack ErrNotFound
		resp, _ = doGet(app, "/empty-nomethod/unmatched")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
	})

	It("scopes method-route ErrorHandler when an endpoint calls ctx.Next() to pass to later routes", func() {
		AddBeamFor(&TestGlobalErrorFiberConfig{})
		AddBeamFor(&TestChainedEarlierController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		registerController(&TestChainedLaterFallbackController{})
		registerController(&TestChainedLaterOwnHandlerController{})

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestChainedEarlierController]())
		Expect(err).NotTo(HaveOccurred())

		// Earlier endpoint fails before ctx.Next() -> earlier controller's ErrorHandler handles it
		resp, body := doGet(app, "/chain/ok?earlierPreFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusPaymentRequired))
		Expect(resp.Header.Get("X-Chain-Earlier")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("chain-earlier"))
		Expect(body).To(Equal("earlier:earlier-pre-boom"))

		// Earlier endpoint passes to later route which succeeds -> 200 OK
		resp, body = doGet(app, "/chain/ok")
		Expect(resp.StatusCode).To(Equal(fiber.StatusOK))
		Expect(resp.Header.Get("X-Chain-Earlier")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())
		Expect(body).To(Equal("chain-ok"))

		// Earlier endpoint fails after ctx.Next() succeeds -> earlier controller's ErrorHandler handles it
		resp, body = doGet(app, "/chain/ok?earlierPostFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusPaymentRequired))
		Expect(resp.Header.Get("X-Chain-Earlier")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("chain-earlier"))
		Expect(body).To(Equal("earlier:earlier-post-boom"))

		// Earlier endpoint passes to later controller without ErrorHandler and propagates its error -> server fallback
		resp, body = doGet(app, "/chain/fallback")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Chain-Earlier")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:later-fallback-boom"))

		// Earlier endpoint replaces downstream error with its own error -> earlier controller's ErrorHandler handles it
		resp, body = doGet(app, "/chain/fallback?earlierReplace=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusPaymentRequired))
		Expect(resp.Header.Get("X-Chain-Earlier")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("chain-earlier"))
		Expect(body).To(Equal("earlier:earlier-replaced-boom"))

		// Earlier endpoint passes to later controller with its own ErrorHandler -> later controller's ErrorHandler handles it
		resp, body = doGet(app, "/chain/own")
		Expect(resp.StatusCode).To(Equal(fiber.StatusNotAcceptable))
		Expect(resp.Header.Get("X-Chain-Earlier")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("chain-later"))
		Expect(body).To(Equal("later:later-own-boom"))

		// Earlier endpoint passes to unmatched route (ErrNotFound) -> server fallback
		resp, _ = doGet(app, "/chain/unmatched")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Chain-Earlier")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
	})

	It("preserves fiber.DefaultErrorHandler for unmatched and downstream routes behind a methodless controller", func() {
		AddBeamFor(&TestScopedNoMethodController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		registerController(&TestScopedDownstreamFallbackController{})

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestScopedNoMethodController]())
		Expect(err).NotTo(HaveOccurred())

		resp, _ := doGet(app, "/scoped/unmatched")
		Expect(resp.StatusCode).To(Equal(fiber.StatusNotFound))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())

		resp, body := doGet(app, "/scoped/downstream-fallback")
		Expect(resp.StatusCode).To(Equal(fiber.StatusInternalServerError))
		Expect(resp.Header.Get("X-Scoped-MW")).To(Equal("ran"))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())
		Expect(body).To(Equal("downstream-fallback-boom"))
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

	It("wraps func(fiber.Ctx) void endpoints with error-handler scope tracking", func() {
		AddBeamFor(&TestGlobalErrorFiberConfig{})
		AddBeamFor(&TestPostNextLoggerPathFilter{})
		AddBeamFor(&TestVoidErrorHandlerController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		registerController(&TestVoidDownstreamPanicController{})

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestVoidErrorHandlerController]())
		Expect(err).NotTo(HaveOccurred())

		// Normal void endpoint succeeds with nil return
		resp, body := doGet(app, "/void-err/ok")
		Expect(resp.StatusCode).To(Equal(fiber.StatusOK))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())
		Expect(body).To(Equal("void-ok"))

		// Void endpoint succeeds, upstream post-Next logger fails -> server fallback
		resp, body = doGet(app, "/void-err/ok?loggerFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:logger-write-failed"))

		// Void endpoint recovers downstream panic -> wrapErrHandler clears downstreamPanicked
		// so a subsequent outer middleware error selects this controller's ErrorHandler
		resp, body = doGet(app, "/void-err/recover?outerFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("void-ctrl"))
		Expect(body).To(Equal("voidCtrl:void-outer-boom"))
	})

	It("wraps func(fiber.Req, fiber.Res, func() error) endpoints preserving Fiber next error behavior", func() {
		AddBeamFor(&TestGlobalErrorFiberConfig{})
		AddBeamFor(&TestPostNextLoggerPathFilter{})
		AddBeamFor(&TestExpressNextVoidController{})
		GetContainer().EnableScanning()
		Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

		registerController(&TestExpressNextDownstreamController{})

		appProvider := GetBeamScopedInstance[FiberAppProvider]()
		app, err := appProvider.Provide(reflect.TypeFor[*TestExpressNextVoidController]())
		Expect(err).NotTo(HaveOccurred())

		// Express void endpoint passes to succeeding downstream route -> 200 OK
		resp, body := doGet(app, "/express-next/ok")
		Expect(resp.StatusCode).To(Equal(fiber.StatusOK))
		Expect(resp.Header.Get("X-Error-Source")).To(BeEmpty())
		Expect(body).To(Equal("express-downstream-ok"))

		// Express void endpoint succeeds, upstream post-Next logger fails -> server fallback
		resp, body = doGet(app, "/express-next/ok?loggerFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:logger-write-failed"))

		// Express void endpoint calls next() and downstream returns error -> preserves Fiber nextErr and server fallback
		resp, body = doGet(app, "/express-next/fail")
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("global"))
		Expect(body).To(Equal("global:express-downstream-boom"))

		// Express void endpoint recovers downstream panic -> wrapErrHandler clears downstreamPanicked
		// so a subsequent outer middleware error selects this controller's ErrorHandler
		resp, body = doGet(app, "/express-next/panic?outerFail=1")
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("express-ctrl"))
		Expect(body).To(Equal("expressCtrl:void-outer-boom"))
	})
})
