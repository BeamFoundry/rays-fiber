package middleware_test

import (
	////"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/testing"
	. "github.com/BeamFoundry/rays/pkg/web"

	. "github.com/BeamFoundry/rays-fiber/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/timeout"
)

type TimeoutTestController struct {
	Controller
	RequestMapping `Path:"/testing"`
	Timeout        `Duration:"10s"`
	captured       *timeout.Config
}

var _ TimeoutNext = &TimeoutTestController{}

var _ TimeoutOnTimeout = &TimeoutTestController{}

var _ TimeoutErrors = &TimeoutTestController{}

var _ TimeoutConfig = &TimeoutTestController{}

// TimeoutNext implements [middleware.TimeoutNext].
func (this *TimeoutTestController) TimeoutNext() func(fiber.Ctx) bool {
	return nil
}

// TimeoutOnTimeout implements [middleware.TimeoutOnTimeout].
func (this *TimeoutTestController) TimeoutOnTimeout() fiber.Handler {
	return func(ctx fiber.Ctx) error { return ctx.SendStatus(fiber.StatusRequestTimeout) }
}

// TimeoutErrors implements [middleware.TimeoutErrors].
func (this *TimeoutTestController) TimeoutErrors() []error {
	return nil
}

// TimeoutConfig implements [middleware.TimeoutConfig].
func (this *TimeoutTestController) TimeoutConfig(cfg *timeout.Config) {
	this.captured = cfg
}

func (this *TimeoutTestController) TimeoutTest(
	_ struct {
		RequestMapping `Path:"/timeout" Method:"GET"`
	},
	ctx fiber.Ctx,
) error {
	return ctx.SendString("hello")
}

var _ = Describe("Timeout", func() {
	It("can use Timeout", func() {
		AddBeamFor(&TimeoutTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		ctrl := GetBeamScopedInstance[*TimeoutTestController]()
		Expect(ctrl).NotTo(BeNil())
		Expect(ctrl.captured).NotTo(BeNil())
		Expect(ctrl.captured.OnTimeout).NotTo(BeNil())
	})
})
