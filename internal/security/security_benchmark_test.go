//go:build benchmark

package security_test

import (
	"encoding/base64"
	"net/http"
	"reflect"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/basicauth"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gmeasure"
	"github.com/valyala/fasthttp"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/testing"
	. "github.com/BeamFoundry/rays/pkg/web"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"

	. "github.com/BeamFoundry/rays-web-security/pkg/config"
	. "github.com/BeamFoundry/rays-web-security/pkg/core"
	. "github.com/BeamFoundry/rays-web-security/pkg/password"
	. "github.com/BeamFoundry/rays-web-security/pkg/testing"
)

type secBenchPayloadMode uint8

const (
	secBenchModePlainText secBenchPayloadMode = iota
	secBenchModeJSON
)

const (
	secBenchPlainText        = "Hello, World!"
	secBenchExpectedJSON     = `{"message":"hello","status":200}`
	secBenchWarmupOps        = 50
	secBenchSamples          = 1000
	secBenchOpsPerSample     = 250
	secBenchAuthWarmupOps    = 5
	secBenchAuthSamples      = 200
	secBenchAuthOpsPerSample = 5
	secBenchBCryptCost       = 4
	secBenchUsername         = "admin"
	secBenchPassword         = "admin"
)

type secBenchJSONPayload struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

var (
	secBenchPayload = secBenchJSONPayload{
		Message: "hello",
		Status:  http.StatusOK,
	}
	currentSecBenchMode secBenchPayloadMode
	secBenchAuthHeader  = "Basic " + base64.StdEncoding.EncodeToString([]byte(secBenchUsername+":"+secBenchPassword))
)

func secBenchWriteCtx(ctx fiber.Ctx, mode secBenchPayloadMode) error {
	if mode == secBenchModeJSON {
		return ctx.JSON(secBenchPayload)
	}
	return ctx.SendString(secBenchPlainText)
}

func secBenchBindTxContextHandler(txMgr TransactionManager) fiber.Handler {
	return func(c fiber.Ctx) error {
		prev := txMgr.GetContext()
		txMgr.SetContext(c.Context())
		defer txMgr.SetContext(prev)
		return c.Next()
	}
}

type secBenchController struct {
	FiberController
	RequestMapping `Path:"/bench"`
}

func (this *secBenchController) Canonical(
	_ struct {
		RequestMapping `Path:"/canonical"`
	},
	ctx fiber.Ctx,
) error {
	return secBenchWriteCtx(ctx, currentSecBenchMode)
}

func (this *secBenchController) CanonicalFactory(
	_ struct {
		RequestMapping `Path:"/canonical_factory"`
	},
) fiber.Handler {
	mode := currentSecBenchMode
	return func(ctx fiber.Ctx) error {
		return secBenchWriteCtx(ctx, mode)
	}
}

func buildSecBenchUserDetails(encoder PasswordEncoder) UserDetailsService {
	uds := InMemoryUserDetailsManager{}.New(encoder)
	uds.NewUser().
		WithUsername(secBenchUsername).
		WithPassword(secBenchPassword).
		WithAuthorities([]GrantedAuthority{Authority("ROLE_ADMIN")}).
		Build()
	return uds
}

func buildSecBenchHttpSecurity() *HttpSecurity {
	return (&HttpSecurityBuilder{}).
		AnyRequest().HasAuthority("ROLE_ADMIN").
		Csrf().Disable().
		Basic().
		SessionCreationPolicy().Stateless().
		Build()
}

type secBenchSecurityConfig struct {
	Configuration
}

func (this *secBenchSecurityConfig) PasswordEncoder() PasswordEncoder {
	return BCryptPasswordEncoder{}.New(secBenchBCryptCost)
}

func (this *secBenchSecurityConfig) UserDetailsService(
	that struct {
		encoder PasswordEncoder `@:"Inject"`
	},
) UserDetailsService {
	return buildSecBenchUserDetails(that.encoder)
}

func (this *secBenchSecurityConfig) HttpSecurity(
	_ struct {
		FiberServer
	},
) *HttpSecurity {
	return buildSecBenchHttpSecurity()
}

type secBenchNoOpSecurityConfig struct {
	Configuration
}

func (this *secBenchNoOpSecurityConfig) PasswordEncoder() PasswordEncoder {
	return NoOpPasswordEncoder{}.New()
}

func (this *secBenchNoOpSecurityConfig) UserDetailsService(
	that struct {
		encoder PasswordEncoder `@:"Inject"`
	},
) UserDetailsService {
	return buildSecBenchUserDetails(that.encoder)
}

func (this *secBenchNoOpSecurityConfig) HttpSecurity(
	_ struct {
		FiberServer
	},
) *HttpSecurity {
	return buildSecBenchHttpSecurity()
}

func buildSecBenchApp(extraBeams ...any) *fiber.App {
	GetContainer().Reset()
	Expect(GetContainer().AddOverride("rays.logging.level", "INFO")).To(Succeed())
	AddBeamFor(&secBenchController{})
	for _, b := range extraBeams {
		AddBeamFor(b)
	}
	GetContainer().EnableScanning()
	Expect(GetContainer().Initialize()).NotTo(HaveOccurred())

	appProvider := GetBeamScopedInstance[FiberAppProvider]()
	app, err := appProvider.Provide(reflect.TypeFor[*secBenchController]())
	Expect(err).NotTo(HaveOccurred())
	Expect(app).NotTo(BeNil())
	return app
}

func registerPlainSecBenchRoutes(app *fiber.App, mode secBenchPayloadMode, txHandler fiber.Handler) {
	group := app.Group("/bench")
	addRoute := func(path string) {
		handler := func(ctx fiber.Ctx) error {
			return secBenchWriteCtx(ctx, mode)
		}
		if txHandler != nil {
			group.Get(path, txHandler, handler)
			return
		}
		group.Get(path, handler)
	}
	addRoute("/canonical")
	addRoute("/canonical_factory")
}

type secBenchRouteCase struct {
	handler      fasthttp.RequestHandler
	name         string
	path         string
	warmupOps    int
	samples      int
	opsPerSample int
	withAuth     bool
}

func runSecBenchExperiment(experimentName string, mode secBenchPayloadMode) {
	expectedBody := secBenchPlainText
	if mode == secBenchModeJSON {
		expectedBody = secBenchExpectedJSON
	}

	currentSecBenchMode = mode

	noSecApp := buildSecBenchApp()
	noopBasicAuthApp := buildSecBenchApp(&secBenchNoOpSecurityConfig{})
	basicAuthApp := buildSecBenchApp(&secBenchSecurityConfig{})

	var txHandler fiber.Handler
	if len(GetContainer().FindBeams(reflect.TypeFor[TransactionManager]())) > 0 {
		txHandler = secBenchBindTxContextHandler(GetBeamScopedInstance[TransactionManager]())
	}

	plainNoSecApp := fiber.New(noSecApp.Config())
	registerPlainSecBenchRoutes(plainNoSecApp, mode, txHandler)

	hashedPassword, hashErr := BCryptPasswordEncoder{}.New(secBenchBCryptCost).Encode([]byte(secBenchPassword))
	Expect(hashErr).NotTo(HaveOccurred())

	plainBasicAuthApp := fiber.New(basicAuthApp.Config())
	plainBasicAuthApp.Use(basicauth.New(basicauth.Config{
		Users: map[string]string{
			secBenchUsername: string(hashedPassword),
		},
	}))
	registerPlainSecBenchRoutes(plainBasicAuthApp, mode, txHandler)

	plainNoSecHandler := plainNoSecApp.Handler()
	noSecHandler := noSecApp.Handler()
	noopBasicAuthHandler := noopBasicAuthApp.Handler()
	plainBasicAuthHandler := plainBasicAuthApp.Handler()
	basicAuthHandler := basicAuthApp.Handler()

	methods := []string{"canonical", "canonical_factory"}
	cases := make([]secBenchRouteCase, 0, len(methods)*5)
	for _, m := range methods {
		p := "/bench/" + m
		cases = append(cases,
			secBenchRouteCase{
				name:         "fiber-no-security/" + m,
				path:         p,
				handler:      plainNoSecHandler,
				warmupOps:    secBenchWarmupOps,
				samples:      secBenchSamples,
				opsPerSample: secBenchOpsPerSample,
			},
			secBenchRouteCase{
				name:         "rays-no-security/" + m,
				path:         p,
				handler:      noSecHandler,
				warmupOps:    secBenchWarmupOps,
				samples:      secBenchSamples,
				opsPerSample: secBenchOpsPerSample,
			},
			secBenchRouteCase{
				name:         "rays-basic-auth-noop/" + m,
				path:         p,
				handler:      noopBasicAuthHandler,
				warmupOps:    secBenchWarmupOps,
				samples:      secBenchSamples,
				opsPerSample: secBenchOpsPerSample,
				withAuth:     true,
			},
			secBenchRouteCase{
				name:         "fiber-basic-auth/" + m,
				path:         p,
				handler:      plainBasicAuthHandler,
				warmupOps:    secBenchAuthWarmupOps,
				samples:      secBenchAuthSamples,
				opsPerSample: secBenchAuthOpsPerSample,
				withAuth:     true,
			},
			secBenchRouteCase{
				name:         "rays-basic-auth/" + m,
				path:         p,
				handler:      basicAuthHandler,
				warmupOps:    secBenchAuthWarmupOps,
				samples:      secBenchAuthSamples,
				opsPerSample: secBenchAuthOpsPerSample,
				withAuth:     true,
			},
		)
	}

	exp := gmeasure.NewExperiment(experimentName)
	stats := make([]gmeasure.Stats, 0, len(cases))

	for _, tc := range cases {
		var fctx fasthttp.RequestCtx
		fctx.Request.Header.SetMethod(http.MethodGet)
		fctx.Request.SetRequestURI(tc.path)

		if tc.withAuth {
			// Verify unauthenticated requests are rejected before benchmarking.
			tc.handler(&fctx)
			Expect(fctx.Response.StatusCode()).To(Equal(http.StatusUnauthorized), "secured route %s should reject unauthenticated request", tc.name)
			fctx.Response.Reset()
			fctx.Request.Header.Set(fiber.HeaderAuthorization, secBenchAuthHeader)
		}

		// Warmup & functional verification.
		tc.handler(&fctx)
		Expect(fctx.Response.StatusCode()).To(Equal(http.StatusOK), "route %s failed", tc.name)
		Expect(string(fctx.Response.Body())).To(Equal(expectedBody), "route %s returned unexpected body", tc.name)
		for range tc.warmupOps {
			fctx.Response.Reset()
			tc.handler(&fctx)
		}

		exp.Sample(func(_ int) {
			start := time.Now()
			for range tc.opsPerSample {
				fctx.Response.Reset()
				tc.handler(&fctx)
			}
			exp.RecordDuration(tc.name, time.Since(start)/time.Duration(tc.opsPerSample), gmeasure.Precision(time.Nanosecond))
		}, gmeasure.SamplingConfig{N: tc.samples})

		stats = append(stats, exp.GetStats(tc.name))
	}

	ranking := gmeasure.RankStats(gmeasure.LowerMeanIsBetter, stats...)
	AddReportEntry(exp.Name, exp)
	AddReportEntry(experimentName+" Ranking", ranking)
}

var _ = Describe("Security Benchmarks", Label("benchmark"), func() {
	It("benchmarks plain string responses without and with BasicAuth HttpSecurity", func() {
		runSecBenchExperiment("Security Plain String Response", secBenchModePlainText)
	})

	It("benchmarks simple JSON object responses without and with BasicAuth HttpSecurity", func() {
		runSecBenchExperiment("Security Simple JSON Response", secBenchModeJSON)
	})
})
