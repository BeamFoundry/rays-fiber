package middleware_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
	. "github.com/BeamFoundry/rays-fiber/pkg/middleware"

	. "github.com/BeamFoundry/rays/pkg/testing"
	. "github.com/BeamFoundry/rays/pkg/web"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/sse"
)

type SSEPathFilter struct {
	FiberPathFilter
	RequestMapping `Method:"GET" Path:"/events"`
	SSE
	captured *sse.Config
}

// SSEHandler implements [middleware.SSEHandler].
func (this *SSEPathFilter) SSEHandler() func(ctx fiber.Ctx, stream *sse.Stream) error {
	return func(_ fiber.Ctx, _ *sse.Stream) error {
		return nil
	}
}

// SSEOnClose implements [middleware.SSEOnClose].
func (this *SSEPathFilter) SSEOnClose() func(ctx fiber.Ctx, err error) {
	return nil
}

// SSEOnDiscard implements [middleware.SSEOnDiscard].
func (this *SSEPathFilter) SSEOnDiscard() func(ctx fiber.Ctx) {
	return func(_ fiber.Ctx) {}
}

var _ SSEConfig = &SSEPathFilter{}

var _ SSEHandler = &SSEPathFilter{}

var _ SSEOnClose = &SSEPathFilter{}

var _ SSEOnDiscard = &SSEPathFilter{}

// SSEConfig implements [middleware.SSEConfig].
func (this *SSEPathFilter) SSEConfig(cfg *sse.Config) {
	this.captured = cfg
}

var _ = Describe("SSE", func() {
	It("can use SSE with Fiber 3.8 keys and SSEOnDiscard", func() {
		cfg := map[string]any{
			"writeTimeout":       "5s",
			"keepOpenOnShutdown": true,
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.sse")).NotTo(HaveOccurred())
		filter := &SSEPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.WriteTimeout).To(Equal(5 * time.Second))
		Expect(filter.captured.KeepOpenOnShutdown).To(BeTrue())
		Expect(filter.captured.OnDiscard).NotTo(BeNil())
	})
})
