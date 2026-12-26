package middleware_test

import (
	////"net/http/httptest"

	. "github.com/BeamFoundry/rays/pkg/lang"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
	. "github.com/BeamFoundry/rays-fiber/pkg/middleware"
	. "github.com/BeamFoundry/rays/pkg/testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/session"
)

type SessionPathFilter struct {
	FiberPathFilter
	Session
	captured *session.Config
}

var _ SessionNext = &SessionPathFilter{}

var _ SessionErrorHandler = &SessionPathFilter{}

var _ SessionKeyGenerator = &SessionPathFilter{}

var _ SessionExtractor = &SessionPathFilter{}

var _ SessionCodec = &SessionPathFilter{}

var _ SessionConfig = &SessionPathFilter{}

// SessionNext implements [middleware.SessionNext].
func (this *SessionPathFilter) SessionNext() func(fiber.Ctx) bool {
	return nil
}

// SessionErrorHandler implements [middleware.SessionErrorHandler].
func (this *SessionPathFilter) SessionErrorHandler() func(fiber.Ctx, error) {
	return nil
}

// SessionKeyGenerator implements [middleware.SessionKeyGenerator].
func (this *SessionPathFilter) SessionKeyGenerator() func() string {
	return nil
}

// SessionExtractor implements [middleware.SessionExtractor].
func (this *SessionPathFilter) SessionExtractor() extractors.Extractor {
	return extractors.Extractor{}
}

// SessionCodec implements [middleware.SessionCodec].
func (this *SessionPathFilter) SessionCodec() session.Codec {
	return session.JSONCodec{}
}

// SessionConfig implements [middleware.SessionConfig].
func (this *SessionPathFilter) SessionConfig(cfg *session.Config) {
	this.captured = cfg
}

func (this *SessionPathFilter) PostConstruct() Error {
	Expect(this.SessionStore()).NotTo(BeNil())
	return nil
}

type SessionYAMLCodecPathFilter struct {
	FiberPathFilter
	Session
	captured *session.Config
}

func (this *SessionYAMLCodecPathFilter) SessionConfig(cfg *session.Config) {
	this.captured = cfg
}

var _ = Describe("Session", func() {
	It("can use Session with Fiber 3.8 keys and SessionCodec interface", func() {
		cfg := map[string]any{
			"storage":           "memory",
			"storageKeyPrefix":  "app:sess:",
			"skipEmptySessions": true,
			"hashStorageKeys":   true,
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.session")).NotTo(HaveOccurred())
		filter := &SessionPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.StorageKeyPrefix).To(Equal("app:sess:"))
		Expect(filter.captured.SkipEmptySessions).To(BeTrue())
		Expect(filter.captured.HashStorageKeys).To(BeTrue())
		Expect(filter.captured.Codec).To(Equal(session.JSONCodec{}))
	})

	It("can configure JSONCodec via YAML codec property", func() {
		cfg := map[string]any{
			"storage": "memory",
			"codec":   "json",
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.session")).NotTo(HaveOccurred())
		filter := &SessionYAMLCodecPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.Codec).To(Equal(session.JSONCodec{}))
	})

	It("keeps default gob codec when YAML codec is gob", func() {
		cfg := map[string]any{
			"storage": "memory",
			"codec":   "gob",
		}
		Expect(GetContainer().LoadConfigAt(cfg, "rays.fiber.servers.primary.session")).NotTo(HaveOccurred())
		filter := &SessionYAMLCodecPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.Codec).To(BeNil())
	})
})
