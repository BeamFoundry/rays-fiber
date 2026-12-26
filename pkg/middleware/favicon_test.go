package middleware_test

import (
	////"net/http/httptest"

	"io/fs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
	. "github.com/BeamFoundry/rays-fiber/pkg/middleware"
	. "github.com/BeamFoundry/rays/pkg/testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/favicon"
)

type FaviconPathFilter struct {
	FiberPathFilter
	Favicon
	captured *favicon.Config
}

var _ FaviconNext = &FaviconPathFilter{}

var _ FaviconFileSystem = &FaviconPathFilter{}

var _ FaviconConfig = &FaviconPathFilter{}

// FaviconNext implements [middleware.FaviconNext].
func (f *FaviconPathFilter) FaviconNext() func(fiber.Ctx) bool {
	return nil
}

// FaviconFileSystem implements [middleware.FaviconFileSystem].
func (f *FaviconPathFilter) FaviconFileSystem() fs.FS {
	return nil
}

// FaviconConfig implements [middleware.FaviconConfig].
func (f *FaviconPathFilter) FaviconConfig(cfg *favicon.Config) {
	f.captured = cfg
}

var _ = Describe("Favicon", func() {
	It("can use Favicon", func() {
		cfg := map[string]any{
			"contentType": "image/svg+xml",
			"maxBytes":    2048,
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.favicon")).NotTo(HaveOccurred())
		filter := &FaviconPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.ContentType).To(Equal("image/svg+xml"))
		Expect(filter.captured.MaxBytes).To(Equal(int64(2048)))
	})
})
