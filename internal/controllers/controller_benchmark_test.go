//go:build benchmark

package controllers_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"time"

	"github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gmeasure"
	"github.com/valyala/fasthttp"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/testing"
	. "github.com/BeamFoundry/rays/pkg/web"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
)

type benchPayloadMode uint8

const (
	benchModePlainText benchPayloadMode = iota
	benchModeJSON
)

const (
	benchPlainText    = "Hello, World!"
	benchExpectedJSON = `{"message":"hello","status":200}`
	benchWarmupOps    = 50
	benchSamples      = 1000
	benchOpsPerSample = 250
)

type benchJSONPayload struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

var (
	benchPayload = benchJSONPayload{
		Message: "hello",
		Status:  http.StatusOK,
	}
	currentBenchMode benchPayloadMode
)

func benchWriteCtx(ctx fiber.Ctx, mode benchPayloadMode) error {
	if mode == benchModeJSON {
		return ctx.JSON(benchPayload)
	}
	return ctx.SendString(benchPlainText)
}

func benchWriteCtxVoid(ctx fiber.Ctx, mode benchPayloadMode) {
	//nolint:errcheck // Void handler benchmark
	benchWriteCtx(ctx, mode)
}

func benchWriteRes(res fiber.Res, mode benchPayloadMode) error {
	if mode == benchModeJSON {
		return res.JSON(benchPayload)
	}
	return res.SendString(benchPlainText)
}

func benchWriteResVoid(res fiber.Res, mode benchPayloadMode) {
	//nolint:errcheck // Void handler benchmark
	benchWriteRes(res, mode)
}

func benchWriteHTTP(w http.ResponseWriter, mode benchPayloadMode) {
	if mode == benchModeJSON {
		w.Header().Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		data, err := json.Marshal(benchPayload)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		//nolint:errcheck // ResponseWriter write error ignored in benchmark
		w.Write(data)
		return
	}
	//nolint:errcheck // ResponseWriter write error ignored in benchmark
	w.Write([]byte(benchPlainText))
}

func benchWriteFastHTTP(ctx *fasthttp.RequestCtx, mode benchPayloadMode) {
	if mode == benchModeJSON {
		ctx.SetContentType(fiber.MIMEApplicationJSON)
		data, err := json.Marshal(benchPayload)
		if err != nil {
			ctx.Error(err.Error(), http.StatusInternalServerError)
			return
		}
		ctx.SetBody(data)
		return
	}
	ctx.SetBodyString(benchPlainText)
}

type benchConcreteHTTPHandler struct {
	mode benchPayloadMode
}

func (h benchConcreteHTTPHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	benchWriteHTTP(w, h.mode)
}

// benchAnnotatedController registers all annotated direct rays-fiber method styles.
type benchAnnotatedController struct {
	Controller
	RequestMapping `Path:"/bench"`
}

// --- Annotated direct methods (uses optimized reflect.Func.Call) ---

func (this *benchAnnotatedController) Canonical(
	_ struct {
		RequestMapping `Path:"/canonical"`
	},
	ctx fiber.Ctx,
) error {
	return benchWriteCtx(ctx, currentBenchMode)
}

func (this *benchAnnotatedController) CanonicalVoid(
	_ struct {
		RequestMapping `Path:"/canonical_void"`
	},
	ctx fiber.Ctx,
) {
	benchWriteCtxVoid(ctx, currentBenchMode)
}

func (this *benchAnnotatedController) Expr(
	_ struct {
		RequestMapping `Path:"/expr"`
	},
	_ fiber.Req, res fiber.Res,
) error {
	return benchWriteRes(res, currentBenchMode)
}

func (this *benchAnnotatedController) ExprVoid(
	_ struct {
		RequestMapping `Path:"/expr_void"`
	},
	_ fiber.Req, res fiber.Res,
) {
	benchWriteResVoid(res, currentBenchMode)
}

func (this *benchAnnotatedController) ExprNt(
	_ struct {
		RequestMapping `Path:"/expr_nt"`
	},
	_ fiber.Req, res fiber.Res, _ func() error,
) error {
	return benchWriteRes(res, currentBenchMode)
}

func (this *benchAnnotatedController) ExprNtVoid(
	_ struct {
		RequestMapping `Path:"/expr_nt_void"`
	},
	_ fiber.Req, res fiber.Res, _ func() error,
) {
	benchWriteResVoid(res, currentBenchMode)
}

func (this *benchAnnotatedController) ExprNtNo(
	_ struct {
		RequestMapping `Path:"/expr_nt_no"`
	},
	_ fiber.Req, res fiber.Res, _ func(),
) error {
	return benchWriteRes(res, currentBenchMode)
}

func (this *benchAnnotatedController) ExprNtNoVoid(
	_ struct {
		RequestMapping `Path:"/expr_nt_no_void"`
	},
	_ fiber.Req, res fiber.Res, _ func(),
) {
	benchWriteResVoid(res, currentBenchMode)
}

func (this *benchAnnotatedController) ExprNtErr(
	_ struct {
		RequestMapping `Path:"/expr_nt_err"`
	},
	_ fiber.Req, res fiber.Res, _ func(error) error,
) error {
	return benchWriteRes(res, currentBenchMode)
}

func (this *benchAnnotatedController) ExprNtErrVoid(
	_ struct {
		RequestMapping `Path:"/expr_nt_err_void"`
	},
	_ fiber.Req, res fiber.Res, _ func(error) error,
) {
	benchWriteResVoid(res, currentBenchMode)
}

func (this *benchAnnotatedController) ExprNtErrNo(
	_ struct {
		RequestMapping `Path:"/expr_nt_err_no"`
	},
	_ fiber.Req, res fiber.Res, _ func(error),
) error {
	return benchWriteRes(res, currentBenchMode)
}

func (this *benchAnnotatedController) ExprNtErrNoVoid(
	_ struct {
		RequestMapping `Path:"/expr_nt_err_no_void"`
	},
	_ fiber.Req, res fiber.Res, _ func(error),
) {
	benchWriteResVoid(res, currentBenchMode)
}

func (this *benchAnnotatedController) HttpFunc(
	_ struct {
		RequestMapping `Path:"/http_func"`
	},
	w http.ResponseWriter, _ *http.Request,
) {
	benchWriteHTTP(w, currentBenchMode)
}

func (this *benchAnnotatedController) Fasthttp(
	_ struct {
		RequestMapping `Path:"/fasthttp"`
	},
	ctx *fasthttp.RequestCtx,
) {
	benchWriteFastHTTP(ctx, currentBenchMode)
}

func (this *benchAnnotatedController) FasthttpErr(
	_ struct {
		RequestMapping `Path:"/fasthttp_err"`
	},
	ctx *fasthttp.RequestCtx,
) error {
	benchWriteFastHTTP(ctx, currentBenchMode)
	return nil
}

// benchFactoryController registers all annotated factory rays-fiber method styles.
type benchFactoryController struct {
	Controller
	RequestMapping `Path:"/bench"`
}

// --- Annotated factory methods (zero reflection at request time) ---

func (this *benchFactoryController) CanonicalFactory(
	_ struct {
		RequestMapping `Path:"/canonical"`
	},
) fiber.Handler {
	mode := currentBenchMode
	return func(ctx fiber.Ctx) error {
		return benchWriteCtx(ctx, mode)
	}
}

func (this *benchFactoryController) CanonicalVoidFactory(
	_ struct {
		RequestMapping `Path:"/canonical_void"`
	},
) func(fiber.Ctx) {
	mode := currentBenchMode
	return func(ctx fiber.Ctx) {
		benchWriteCtxVoid(ctx, mode)
	}
}

func (this *benchFactoryController) ExprFactory(
	_ struct {
		RequestMapping `Path:"/expr"`
	},
) func(fiber.Req, fiber.Res) error {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res) error {
		return benchWriteRes(res, mode)
	}
}

func (this *benchFactoryController) ExprVoidFactory(
	_ struct {
		RequestMapping `Path:"/expr_void"`
	},
) func(fiber.Req, fiber.Res) {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res) {
		benchWriteResVoid(res, mode)
	}
}

func (this *benchFactoryController) ExprNtFactory(
	_ struct {
		RequestMapping `Path:"/expr_nt"`
	},
) func(fiber.Req, fiber.Res, func() error) error {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res, _ func() error) error {
		return benchWriteRes(res, mode)
	}
}

func (this *benchFactoryController) ExprNtVoidFactory(
	_ struct {
		RequestMapping `Path:"/expr_nt_void"`
	},
) func(fiber.Req, fiber.Res, func() error) {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res, _ func() error) {
		benchWriteResVoid(res, mode)
	}
}

func (this *benchFactoryController) ExprNtNoFactory(
	_ struct {
		RequestMapping `Path:"/expr_nt_no"`
	},
) func(fiber.Req, fiber.Res, func()) error {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res, _ func()) error {
		return benchWriteRes(res, mode)
	}
}

func (this *benchFactoryController) ExprNtNoVoidFactory(
	_ struct {
		RequestMapping `Path:"/expr_nt_no_void"`
	},
) func(fiber.Req, fiber.Res, func()) {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res, _ func()) {
		benchWriteResVoid(res, mode)
	}
}

func (this *benchFactoryController) ExprNtErrFactory(
	_ struct {
		RequestMapping `Path:"/expr_nt_err"`
	},
) func(fiber.Req, fiber.Res, func(error) error) error {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res, _ func(error) error) error {
		return benchWriteRes(res, mode)
	}
}

func (this *benchFactoryController) ExprNtErrVoidFactory(
	_ struct {
		RequestMapping `Path:"/expr_nt_err_void"`
	},
) func(fiber.Req, fiber.Res, func(error) error) {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res, _ func(error) error) {
		benchWriteResVoid(res, mode)
	}
}

func (this *benchFactoryController) ExprNtErrNoFactory(
	_ struct {
		RequestMapping `Path:"/expr_nt_err_no"`
	},
) func(fiber.Req, fiber.Res, func(error)) error {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res, _ func(error)) error {
		return benchWriteRes(res, mode)
	}
}

func (this *benchFactoryController) ExprNtErrNoVoidFactory(
	_ struct {
		RequestMapping `Path:"/expr_nt_err_no_void"`
	},
) func(fiber.Req, fiber.Res, func(error)) {
	mode := currentBenchMode
	return func(_ fiber.Req, res fiber.Res, _ func(error)) {
		benchWriteResVoid(res, mode)
	}
}

func (this *benchFactoryController) HttpHandlerFunc(
	_ struct {
		RequestMapping `Path:"/http_handler_func"`
	},
) http.HandlerFunc {
	mode := currentBenchMode
	return func(w http.ResponseWriter, _ *http.Request) {
		benchWriteHTTP(w, mode)
	}
}

func (this *benchFactoryController) HttpHandler(
	_ struct {
		RequestMapping `Path:"/http_handler"`
	},
) http.Handler {
	return benchConcreteHTTPHandler{mode: currentBenchMode}
}

func (this *benchFactoryController) HttpFuncFactory(
	_ struct {
		RequestMapping `Path:"/http_func"`
	},
) func(http.ResponseWriter, *http.Request) {
	mode := currentBenchMode
	return func(w http.ResponseWriter, _ *http.Request) {
		benchWriteHTTP(w, mode)
	}
}

func (this *benchFactoryController) FasthttpHandler(
	_ struct {
		RequestMapping `Path:"/fasthttp_handler"`
	},
) fasthttp.RequestHandler {
	mode := currentBenchMode
	return func(ctx *fasthttp.RequestCtx) {
		benchWriteFastHTTP(ctx, mode)
	}
}

func (this *benchFactoryController) FasthttpFactory(
	_ struct {
		RequestMapping `Path:"/fasthttp"`
	},
) func(*fasthttp.RequestCtx) {
	mode := currentBenchMode
	return func(ctx *fasthttp.RequestCtx) {
		benchWriteFastHTTP(ctx, mode)
	}
}

func (this *benchFactoryController) FasthttpErrFactory(
	_ struct {
		RequestMapping `Path:"/fasthttp_err"`
	},
) func(*fasthttp.RequestCtx) error {
	mode := currentBenchMode
	return func(ctx *fasthttp.RequestCtx) error {
		benchWriteFastHTTP(ctx, mode)
		return nil
	}
}

// --- Strict controllers (no anonymous struct, resolved via Method().Interface()) ---

type benchStrictCanonical struct {
	Controller
	RequestMapping `Path:"/bench/canonical"`
}

func (this *benchStrictCanonical) Handle(ctx fiber.Ctx) error {
	return benchWriteCtx(ctx, currentBenchMode)
}

type benchStrictCanonicalVoid struct {
	Controller
	RequestMapping `Path:"/bench/canonical_void"`
}

func (this *benchStrictCanonicalVoid) Handle(ctx fiber.Ctx) {
	benchWriteCtxVoid(ctx, currentBenchMode)
}

type benchStrictExpr struct {
	Controller
	RequestMapping `Path:"/bench/expr"`
}

func (this *benchStrictExpr) Handle(_ fiber.Req, res fiber.Res) error {
	return benchWriteRes(res, currentBenchMode)
}

type benchStrictExprVoid struct {
	Controller
	RequestMapping `Path:"/bench/expr_void"`
}

func (this *benchStrictExprVoid) Handle(_ fiber.Req, res fiber.Res) {
	benchWriteResVoid(res, currentBenchMode)
}

type benchStrictExprNt struct {
	Controller
	RequestMapping `Path:"/bench/expr_nt"`
}

func (this *benchStrictExprNt) Handle(_ fiber.Req, res fiber.Res, _ func() error) error {
	return benchWriteRes(res, currentBenchMode)
}

type benchStrictExprNtVoid struct {
	Controller
	RequestMapping `Path:"/bench/expr_nt_void"`
}

func (this *benchStrictExprNtVoid) Handle(_ fiber.Req, res fiber.Res, _ func() error) {
	benchWriteResVoid(res, currentBenchMode)
}

type benchStrictExprNtNo struct {
	Controller
	RequestMapping `Path:"/bench/expr_nt_no"`
}

func (this *benchStrictExprNtNo) Handle(_ fiber.Req, res fiber.Res, _ func()) error {
	return benchWriteRes(res, currentBenchMode)
}

type benchStrictExprNtNoVoid struct {
	Controller
	RequestMapping `Path:"/bench/expr_nt_no_void"`
}

func (this *benchStrictExprNtNoVoid) Handle(_ fiber.Req, res fiber.Res, _ func()) {
	benchWriteResVoid(res, currentBenchMode)
}

type benchStrictExprNtErr struct {
	Controller
	RequestMapping `Path:"/bench/expr_nt_err"`
}

func (this *benchStrictExprNtErr) Handle(_ fiber.Req, res fiber.Res, _ func(error) error) error {
	return benchWriteRes(res, currentBenchMode)
}

type benchStrictExprNtErrVoid struct {
	Controller
	RequestMapping `Path:"/bench/expr_nt_err_void"`
}

func (this *benchStrictExprNtErrVoid) Handle(_ fiber.Req, res fiber.Res, _ func(error) error) {
	benchWriteResVoid(res, currentBenchMode)
}

type benchStrictExprNtErrNo struct {
	Controller
	RequestMapping `Path:"/bench/expr_nt_err_no"`
}

func (this *benchStrictExprNtErrNo) Handle(_ fiber.Req, res fiber.Res, _ func(error)) error {
	return benchWriteRes(res, currentBenchMode)
}

type benchStrictExprNtErrNoVoid struct {
	Controller
	RequestMapping `Path:"/bench/expr_nt_err_no_void"`
}

func (this *benchStrictExprNtErrNoVoid) Handle(_ fiber.Req, res fiber.Res, _ func(error)) {
	benchWriteResVoid(res, currentBenchMode)
}

type benchStrictHttpHandlerFunc struct {
	Controller
	RequestMapping `Path:"/bench/http_handler_func"`
}

func (this *benchStrictHttpHandlerFunc) Handle() http.HandlerFunc {
	mode := currentBenchMode
	return func(w http.ResponseWriter, _ *http.Request) {
		benchWriteHTTP(w, mode)
	}
}

type benchStrictHttpHandler struct {
	Controller
	RequestMapping `Path:"/bench/http_handler"`
}

func (this *benchStrictHttpHandler) Handle() http.Handler {
	return benchConcreteHTTPHandler{mode: currentBenchMode}
}

type benchStrictHttpFunc struct {
	Controller
	RequestMapping `Path:"/bench/http_func"`
}

func (this *benchStrictHttpFunc) Handle(w http.ResponseWriter, _ *http.Request) {
	benchWriteHTTP(w, currentBenchMode)
}

type benchStrictFasthttp struct {
	Controller
	RequestMapping `Path:"/bench/fasthttp"`
}

func (this *benchStrictFasthttp) Handle(ctx *fasthttp.RequestCtx) {
	benchWriteFastHTTP(ctx, currentBenchMode)
}

type benchStrictFasthttpErr struct {
	Controller
	RequestMapping `Path:"/bench/fasthttp_err"`
}

func (this *benchStrictFasthttpErr) Handle(ctx *fasthttp.RequestCtx) error {
	benchWriteFastHTTP(ctx, currentBenchMode)
	return nil
}

func benchBindTxContextHandler(txMgr TransactionManager) fiber.Handler {
	return func(c fiber.Ctx) error {
		prev := txMgr.GetContext()
		txMgr.SetContext(c.Context())
		defer txMgr.SetContext(prev)
		return c.Next()
	}
}

func registerPlainFiberBenchRoutes(app *fiber.App, mode benchPayloadMode, txHandler fiber.Handler) {
	group := app.Group("/bench")
	addRoute := func(path string, handler any) {
		if txHandler != nil {
			group.Get(path, txHandler, handler)
			return
		}
		group.Get(path, handler)
	}

	addRoute("/canonical", func(ctx fiber.Ctx) error {
		return benchWriteCtx(ctx, mode)
	})
	addRoute("/canonical_void", func(ctx fiber.Ctx) {
		benchWriteCtxVoid(ctx, mode)
	})
	addRoute("/expr", func(_ fiber.Req, res fiber.Res) error {
		return benchWriteRes(res, mode)
	})
	addRoute("/expr_void", func(_ fiber.Req, res fiber.Res) {
		benchWriteResVoid(res, mode)
	})
	addRoute("/expr_nt", func(_ fiber.Req, res fiber.Res, _ func() error) error {
		return benchWriteRes(res, mode)
	})
	addRoute("/expr_nt_void", func(_ fiber.Req, res fiber.Res, _ func() error) {
		benchWriteResVoid(res, mode)
	})
	addRoute("/expr_nt_no", func(_ fiber.Req, res fiber.Res, _ func()) error {
		return benchWriteRes(res, mode)
	})
	addRoute("/expr_nt_no_void", func(_ fiber.Req, res fiber.Res, _ func()) {
		benchWriteResVoid(res, mode)
	})
	addRoute("/expr_nt_err", func(_ fiber.Req, res fiber.Res, _ func(error) error) error {
		return benchWriteRes(res, mode)
	})
	addRoute("/expr_nt_err_void", func(_ fiber.Req, res fiber.Res, _ func(error) error) {
		benchWriteResVoid(res, mode)
	})
	addRoute("/expr_nt_err_no", func(_ fiber.Req, res fiber.Res, _ func(error)) error {
		return benchWriteRes(res, mode)
	})
	addRoute("/expr_nt_err_no_void", func(_ fiber.Req, res fiber.Res, _ func(error)) {
		benchWriteResVoid(res, mode)
	})
	addRoute("/http_handler_func", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		benchWriteHTTP(w, mode)
	}))
	addRoute("/http_handler", http.Handler(benchConcreteHTTPHandler{mode: mode}))
	addRoute("/http_func", func(w http.ResponseWriter, _ *http.Request) {
		benchWriteHTTP(w, mode)
	})
	addRoute("/fasthttp", fasthttp.RequestHandler(func(ctx *fasthttp.RequestCtx) {
		benchWriteFastHTTP(ctx, mode)
	}))
	addRoute("/fasthttp_err", func(ctx *fasthttp.RequestCtx) error {
		benchWriteFastHTTP(ctx, mode)
		return nil
	})
	addRoute("/fasthttp_handler", func(_ fiber.Ctx) error { return nil })
}

func registerRaysStrictBenchControllers() {
	AddBeamFor(&benchStrictCanonical{})
	AddBeamFor(&benchStrictCanonicalVoid{})
	AddBeamFor(&benchStrictExpr{})
	AddBeamFor(&benchStrictExprVoid{})
	AddBeamFor(&benchStrictExprNt{})
	AddBeamFor(&benchStrictExprNtVoid{})
	AddBeamFor(&benchStrictExprNtNo{})
	AddBeamFor(&benchStrictExprNtNoVoid{})
	AddBeamFor(&benchStrictExprNtErr{})
	AddBeamFor(&benchStrictExprNtErrVoid{})
	AddBeamFor(&benchStrictExprNtErrNo{})
	AddBeamFor(&benchStrictExprNtErrNoVoid{})
	AddBeamFor(&benchStrictHttpHandlerFunc{})
	AddBeamFor(&benchStrictHttpHandler{})
	AddBeamFor(&benchStrictHttpFunc{})
	AddBeamFor(&benchStrictFasthttp{})
	AddBeamFor(&benchStrictFasthttpErr{})
}

func buildRaysBenchApp(register func(), extraPaths ...string) *fiber.App {
	GetContainer().Reset()
	register()
	GetContainer().EnableScanning()
	Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

	appProvider := GetBeamScopedInstance[FiberAppProvider]()
	app, err := appProvider.Provide(reflect.TypeFor[*benchAnnotatedController]())
	Expect(err).NotTo(HaveOccurred())
	Expect(app).NotTo(BeNil())

	for _, p := range extraPaths {
		app.Get(p, func(_ fiber.Ctx) error { return nil })
	}
	return app
}

type benchRouteCase struct {
	handler fasthttp.RequestHandler
	name    string
	path    string
}

func runBenchExperiment(experimentName string, mode benchPayloadMode) {
	expectedBody := benchPlainText
	if mode == benchModeJSON {
		expectedBody = benchExpectedJSON
	}

	currentBenchMode = mode

	// Each implementation runs in its own Fiber App with identical /bench/<method>
	// paths, route count (18), Fiber config, and transaction-context binding to
	// isolate controller method-dispatch overhead.
	factoryApp := buildRaysBenchApp(func() { AddBeamFor(&benchFactoryController{}) })
	strictApp := buildRaysBenchApp(registerRaysStrictBenchControllers, "/bench/fasthttp_handler")
	annotatedApp := buildRaysBenchApp(
		func() { AddBeamFor(&benchAnnotatedController{}) },
		"/bench/http_handler_func",
		"/bench/http_handler",
		"/bench/fasthttp_handler",
	)

	var txHandler fiber.Handler
	if len(GetContainer().FindBeams(reflect.TypeFor[TransactionManager]())) > 0 {
		txHandler = benchBindTxContextHandler(GetBeamScopedInstance[TransactionManager]())
	}

	plainApp := fiber.New(factoryApp.Config())
	registerPlainFiberBenchRoutes(plainApp, mode, txHandler)

	plainHandler := plainApp.Handler()
	factoryHandler := factoryApp.Handler()
	strictHandler := strictApp.Handler()
	annotatedHandler := annotatedApp.Handler()

	methodNames := []string{
		"canonical",
		"canonical_void",
		"expr",
		"expr_void",
		"expr_nt",
		"expr_nt_void",
		"expr_nt_no",
		"expr_nt_no_void",
		"expr_nt_err",
		"expr_nt_err_void",
		"expr_nt_err_no",
		"expr_nt_err_no_void",
		"http_handler_func",
		"http_handler",
		"http_func",
		"fasthttp",
		"fasthttp_err",
	}

	cases := make([]benchRouteCase, 0, len(methodNames)*4)
	for _, m := range methodNames {
		p := "/bench/" + m
		cases = append(cases,
			benchRouteCase{name: "fiber/" + m, path: p, handler: plainHandler},
			benchRouteCase{name: "rays-factory/" + m, path: p, handler: factoryHandler},
			benchRouteCase{name: "rays-strict/" + m, path: p, handler: strictHandler},
		)
		if m != "http_handler_func" && m != "http_handler" {
			cases = append(cases,
				benchRouteCase{name: "rays-annotated/" + m, path: p, handler: annotatedHandler},
			)
		}
	}
	cases = append(cases, benchRouteCase{
		name:    "rays-factory/fasthttp_handler",
		path:    "/bench/fasthttp_handler",
		handler: factoryHandler,
	})

	exp := gmeasure.NewExperiment(experimentName)

	stats := make([]gmeasure.Stats, 0, len(cases))
	for _, tc := range cases {
		var fctx fasthttp.RequestCtx
		fctx.Request.Header.SetMethod(http.MethodGet)
		fctx.Request.SetRequestURI(tc.path)

		// Warmup & functional verification.
		tc.handler(&fctx)
		Expect(fctx.Response.StatusCode()).To(Equal(http.StatusOK), "route %s failed", tc.name)
		Expect(string(fctx.Response.Body())).To(Equal(expectedBody), "route %s returned unexpected body", tc.name)
		for range benchWarmupOps {
			fctx.Response.Reset()
			tc.handler(&fctx)
		}

		exp.Sample(func(_ int) {
			start := time.Now()
			for range benchOpsPerSample {
				fctx.Response.Reset()
				tc.handler(&fctx)
			}
			exp.RecordDuration(tc.name, time.Since(start)/benchOpsPerSample, gmeasure.Precision(time.Nanosecond))
		}, gmeasure.SamplingConfig{N: benchSamples})

		stats = append(stats, exp.GetStats(tc.name))
	}

	ranking := gmeasure.RankStats(gmeasure.LowerMeanIsBetter, stats...)
	AddReportEntry(exp.Name, exp)
	AddReportEntry(experimentName+" Ranking", ranking)
}

var _ = Describe("Controller Benchmarks", Label("benchmark"), func() {
	It("benchmarks plain string responses across Fiber and rays-fiber methods", func() {
		runBenchExperiment("Plain String Response", benchModePlainText)
	})

	It("benchmarks simple JSON object responses across Fiber and rays-fiber methods", func() {
		runBenchExperiment("Simple JSON Response", benchModeJSON)
	})
})
