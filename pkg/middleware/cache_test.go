package middleware_test

import (
	"time"

	"github.com/gofiber/fiber/v3"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
	. "github.com/BeamFoundry/rays-fiber/pkg/middleware"
	. "github.com/BeamFoundry/rays/pkg/testing"

	"github.com/gofiber/fiber/v3/middleware/cache"
)

type CachePathFilter struct {
	FiberPathFilter
	Cache
	captured *cache.Config
}

var _ CacheNext = &CachePathFilter{}

var _ CacheInvalidator = &CachePathFilter{}

var _ CacheKeyGenerator = &CachePathFilter{}

var _ CacheExpirationGenerator = &CachePathFilter{}

var _ CacheConfig = &CachePathFilter{}

// CacheConfig implements [middleware.CacheNext].
func (this *CachePathFilter) CacheNext() func(fiber.Ctx) bool {
	return nil
}

// CacheConfig implements [middleware.CacheInvalidator].
func (this *CachePathFilter) CacheInvalidator() func(fiber.Ctx) bool {
	return nil
}

// CacheConfig implements [middleware.CacheKeyGenerator].
func (this *CachePathFilter) CacheKeyGenerator() func(fiber.Ctx) string {
	return cache.ConfigDefault.KeyGenerator
}

// CacheConfig implements [middleware.CacheExpirationGenerator].
func (this *CachePathFilter) CacheExpirationGenerator() func(fiber.Ctx, *cache.Config) time.Duration {
	return nil
}

// CacheConfig implements [middleware.CacheConfig].
func (this *CachePathFilter) CacheConfig(cfg *cache.Config) {
	this.captured = cfg
}

var _ = Describe("Cache", func() {
	It("can use Cache with Fiber 3.8 configuration keys", func() {
		config := map[string]any{
			"storage":                       "memory",
			"disableCacheControl":           true,
			"disableMaxBytes":               true,
			"allowStaleCredentialResponses": true,
			"keyCookies":                    []any{"session_id"},
			"keyCredentialHeaders":          []any{"X-Custom-Token"},
		}
		Expect(GetContainer().LoadConfigAt(config, "rays.fiber.servers.primary.cache")).NotTo(HaveOccurred())
		filter := &CachePathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.DisableCacheControl).To(BeTrue())
		Expect(filter.captured.DisableMaxBytes).To(BeTrue())
		Expect(filter.captured.AllowStaleCredentialResponses).To(BeTrue())
		Expect(filter.captured.KeyCookies).To(Equal([]string{"session_id"}))
		Expect(filter.captured.KeyCredentialHeaders).To(Equal([]string{"X-Custom-Token"}))
		Expect(filter.captured.MaxBytes).To(Equal(uint(1048576)))
	})
})
