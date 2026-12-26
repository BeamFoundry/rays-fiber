package middleware_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
	. "github.com/BeamFoundry/rays-fiber/pkg/middleware"

	. "github.com/BeamFoundry/rays/pkg/testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/paginate"
)

type PaginatePathFilter struct {
	FiberPathFilter
	Paginate
	captured *paginate.Config
}

var _ PaginateNext = &PaginatePathFilter{}

var _ PaginateLinkPrefix = &PaginatePathFilter{}

var _ PaginateConfig = &PaginatePathFilter{}

// PaginateNext implements [middleware.PaginateNext].
func (this *PaginatePathFilter) PaginateNext() func(fiber.Ctx) bool {
	return nil
}

// PaginateLinkPrefix implements [middleware.PaginateLinkPrefix].
func (this *PaginatePathFilter) PaginateLinkPrefix() func(fiber.Ctx) string {
	return func(_ fiber.Ctx) string { return "https://api.example.com" }
}

// PaginateConfig implements [middleware.PaginateConfig].
func (this *PaginatePathFilter) PaginateConfig(cfg *paginate.Config) {
	this.captured = cfg
}

var _ = Describe("Paginate", func() {
	It("can use Paginate with Fiber 3.8 keys and interfaces", func() {
		secret := "0123456789abcdef0123456789abcdef"
		cfg := map[string]any{
			"previousCursorKey": "before",
			"cursorSecret":      secret,
			"strict":            true,
			"linkHeader":        true,
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.paginate")).NotTo(HaveOccurred())
		filter := &PaginatePathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.PreviousCursorKey).To(Equal("before"))
		Expect(filter.captured.CursorSecret).To(Equal([]byte(secret)))
		Expect(filter.captured.Strict).To(BeTrue())
		Expect(filter.captured.LinkHeader).To(BeTrue())
		Expect(filter.captured.LinkPrefix).NotTo(BeNil())
	})
})
