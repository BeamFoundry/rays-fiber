package middleware_test

import (
	////"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
	. "github.com/BeamFoundry/rays-fiber/pkg/middleware"
	. "github.com/BeamFoundry/rays/pkg/testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/idempotency"
)

type IdempotencyPathFilter struct {
	FiberPathFilter
	Idempotency
	captured *idempotency.Config
}

var _ IdempotencyNext = &IdempotencyPathFilter{}

var _ IdempotencyKeyHeaderValidate = &IdempotencyPathFilter{}

var _ IdempotencyKeyScope = &IdempotencyPathFilter{}

var _ IdempotencyFingerprint = &IdempotencyPathFilter{}

var _ IdempotencyLocker = &IdempotencyPathFilter{}

var _ IdempotencyConfig = &IdempotencyPathFilter{}

// IdempotencyNext implements [middleware.IdempotencyNext].
func (i *IdempotencyPathFilter) IdempotencyNext() func(fiber.Ctx) bool {
	return nil
}

// IdempotencyKeyHeaderValidate implements [middleware.IdempotencyKeyHeaderValidate].
func (i *IdempotencyPathFilter) IdempotencyKeyHeaderValidate() func(string) error {
	return idempotency.ConfigDefault.KeyHeaderValidate
}

// IdempotencyKeyScope implements [middleware.IdempotencyKeyScope].
func (i *IdempotencyPathFilter) IdempotencyKeyScope() func(fiber.Ctx) string {
	return func(_ fiber.Ctx) string { return "tenant" }
}

// IdempotencyFingerprint implements [middleware.IdempotencyFingerprint].
func (i *IdempotencyPathFilter) IdempotencyFingerprint() func(fiber.Ctx) []byte {
	return func(_ fiber.Ctx) []byte { return []byte("fp") }
}

// IdempotencyLocker implements [middleware.IdempotencyLocker].
func (i *IdempotencyPathFilter) IdempotencyLocker() idempotency.Locker {
	return nil
}

// IdempotencyConfig implements [middleware.IdempotencyConfig].
func (i *IdempotencyPathFilter) IdempotencyConfig(cfg *idempotency.Config) {
	i.captured = cfg
}

type IdempotencyLockPathFilter struct {
	FiberPathFilter
	Idempotency
	captured *idempotency.Config
}

func (i *IdempotencyLockPathFilter) IdempotencyConfig(cfg *idempotency.Config) {
	i.captured = cfg
}

var _ = Describe("Idempotency", func() {
	It("can use Idempotency with Fiber 3.8 keys and interfaces", func() {
		cfg := map[string]any{
			"storage": "memory",
			"keepResponseHeaders": []any{
				"X-Follow",
			},
			"replayHeader":          "X-Idempotency-Replayed",
			"requireKey":            true,
			"disableValueRedaction": true,
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.idempotency")).NotTo(HaveOccurred())
		filter := &IdempotencyPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.ReplayHeader).To(Equal("X-Idempotency-Replayed"))
		Expect(filter.captured.RequireKey).To(BeTrue())
		Expect(filter.captured.DisableValueRedaction).To(BeTrue())
		Expect(filter.captured.KeyScope).NotTo(BeNil())
		Expect(filter.captured.Fingerprint).NotTo(BeNil())
	})

	It("can configure MaxEntries when using default storage", func() {
		cfg := map[string]any{
			"maxEntries": 512,
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.idempotency")).NotTo(HaveOccurred())
		filter := &IdempotencyLockPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.MaxEntries).To(Equal(512))
	})

	It("can configure ConflictLock via YAML lock property", func() {
		cfg := map[string]any{
			"storage": "memory",
			"lock":    "conflict",
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.idempotency")).NotTo(HaveOccurred())
		filter := &IdempotencyLockPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.Lock).To(BeAssignableToTypeOf(&idempotency.ConflictLock{}))
	})

	It("can configure MemoryLock via YAML lock property", func() {
		cfg := map[string]any{
			"storage": "memory",
			"lock":    "memory",
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.idempotency")).NotTo(HaveOccurred())
		filter := &IdempotencyLockPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.Lock).To(BeAssignableToTypeOf(&idempotency.MemoryLock{}))
	})
})
