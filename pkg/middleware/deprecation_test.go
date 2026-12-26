package middleware_test

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/deprecation"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
	. "github.com/BeamFoundry/rays-fiber/pkg/middleware"
	. "github.com/BeamFoundry/rays/pkg/testing"
)

type DeprecationPathFilter struct {
	FiberPathFilter
	Deprecation
	captured *deprecation.Config
}

var _ DeprecationNext = &DeprecationPathFilter{}

var _ DeprecationConfig = &DeprecationPathFilter{}

// DeprecationNext implements [middleware.DeprecationNext].
func (this *DeprecationPathFilter) DeprecationNext() func(fiber.Ctx) bool {
	return func(_ fiber.Ctx) bool { return false }
}

// DeprecationConfig implements [middleware.DeprecationConfig].
func (this *DeprecationPathFilter) DeprecationConfig(cfg *deprecation.Config) {
	this.captured = cfg
	if cfg.Link == "" && cfg.Deprecation.IsZero() && cfg.Sunset.IsZero() && cfg.SunsetLink == "" {
		cfg.Link = "https://example.com/fallback-deprecation"
	}
}

var _ = Describe("Deprecation", func() {
	It("can configure Deprecation from YAML properties and interfaces", func() {
		depTime := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		sunsetTime := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
		cfg := map[string]any{
			"deprecation": depTime.Format(time.RFC3339),
			"sunset":      sunsetTime.Format(time.RFC3339),
			"link":        "https://example.com/deprecation",
			"sunsetLink":  "https://example.com/sunset",
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.deprecation")).NotTo(HaveOccurred())
		filter := &DeprecationPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.Deprecation).To(BeTemporally("==", depTime))
		Expect(filter.captured.Sunset).To(BeTemporally("==", sunsetTime))
		Expect(filter.captured.Link).To(Equal("https://example.com/deprecation"))
		Expect(filter.captured.SunsetLink).To(Equal("https://example.com/sunset"))
		Expect(filter.captured.Next).NotTo(BeNil())
	})

	It("can configure Deprecation programmatically via DeprecationConfig", func() {
		filter := &DeprecationPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.Link).To(Equal("https://example.com/fallback-deprecation"))
	})
})
