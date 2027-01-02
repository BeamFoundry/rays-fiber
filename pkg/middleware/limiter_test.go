package middleware_test

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/BeamFoundry/rays-fiber/pkg/core"
	. "github.com/BeamFoundry/rays-fiber/pkg/middleware"
	. "github.com/BeamFoundry/rays/pkg/testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

type logRecord struct {
	message string
	level   slog.Level
}

type logRecorder struct {
	records []logRecord
	mu      sync.Mutex
}

func (r *logRecorder) append(level slog.Level, message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records = append(r.records, logRecord{message: message, level: level})
}

func (r *logRecorder) hasWarningContaining(substr string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, rec := range r.records {
		if rec.level == slog.LevelWarn && strings.Contains(rec.message, substr) {
			return true
		}
	}
	return false
}

type recordingLogHandler struct {
	next     slog.Handler
	recorder *logRecorder
}

func (h *recordingLogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

//nolint:gocritic // Signature required by slog.Handler interface
func (h *recordingLogHandler) Handle(ctx context.Context, rec slog.Record) error {
	h.recorder.append(rec.Level, rec.Message)
	//nolint:wrapcheck // Delegating slog.Handler
	return h.next.Handle(ctx, rec)
}

func (h *recordingLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &recordingLogHandler{next: h.next.WithAttrs(attrs), recorder: h.recorder}
}

func (h *recordingLogHandler) WithGroup(name string) slog.Handler {
	return &recordingLogHandler{next: h.next.WithGroup(name), recorder: h.recorder}
}

type LimiterPathFilter struct {
	FiberPathFilter
	Limiter
	captured *limiter.Config
}

// LimiterNext implements [middleware.LimiterNext].
func (l *LimiterPathFilter) LimiterNext() func(fiber.Ctx) bool {
	return nil
}

// LimiterMaxFunc implements [middleware.LimiterMaxFunc].
func (l *LimiterPathFilter) LimiterMaxFunc() func(c fiber.Ctx) int {
	return nil
}

// LimiterExpirationFunc implements [middleware.LimiterExpirationFunc].
func (l *LimiterPathFilter) LimiterExpirationFunc() func(c fiber.Ctx) time.Duration {
	return func(_ fiber.Ctx) time.Duration { return time.Minute }
}

// LimiterKeyGenerator implements [middleware.LimiterKeyGenerator].
func (l *LimiterPathFilter) LimiterKeyGenerator() func(fiber.Ctx) string {
	return nil
}

// LimiterLimitReached implements [middleware.LimiterLimitReached].
func (l *LimiterPathFilter) LimiterLimitReached() fiber.Handler {
	return nil
}

// LimiterConfig implements [middleware.LimiterConfig].
func (l *LimiterPathFilter) LimiterConfig(cfg *limiter.Config) {
	l.captured = cfg
}

var _ LimiterNext = &LimiterPathFilter{}

var _ LimiterMaxFunc = &LimiterPathFilter{}

var _ LimiterExpirationFunc = &LimiterPathFilter{}

var _ LimiterKeyGenerator = &LimiterPathFilter{}

var _ LimiterLimitReached = &LimiterPathFilter{}

var _ LimiterConfig = &LimiterPathFilter{}

type nonIncrementStorage struct {
	fiber.Storage
}

type NonIncrementAtomicLimiterPathFilter struct {
	FiberPathFilter
	Limiter
	captured *limiter.Config
}

func (l *NonIncrementAtomicLimiterPathFilter) LimiterConfig(cfg *limiter.Config) {
	cfg.LimiterMiddleware = limiter.AtomicFixedWindow{}
	cfg.Storage = nonIncrementStorage{Storage: cfg.Storage}
	l.captured = cfg
}

type PointerAtomicLimiterPathFilter struct {
	FiberPathFilter
	Limiter
	captured *limiter.Config
}

func (l *PointerAtomicLimiterPathFilter) LimiterConfig(cfg *limiter.Config) {
	cfg.LimiterMiddleware = &limiter.AtomicFixedWindow{}
	l.captured = cfg
}

var _ = Describe("Limiter", func() {
	storage := map[string]any{
		"storage": "memory",
	}
	testLimiter := func(h string) *LimiterPathFilter {
		handler := map[string]any{
			"handler":               h,
			"disableHeaders":        true,
			"disableValueRedaction": true,
		}
		Expect(GetContainer().LoadConfigAt(storage, "rays.fiber.servers.primary.limiter")).NotTo(HaveOccurred())
		Expect(GetContainer().LoadConfigAt(handler, "rays.fiber.servers.primary.limiter")).NotTo(HaveOccurred())
		filter := &LimiterPathFilter{}
		AddBeamFor(filter)
		AddBeamFor(&MiddlewareTestController{})
		GetContainer().EnableScanning()
		err := GetContainer().Initialize()
		Expect(err).NotTo(HaveOccurred())
		Expect(filter.captured).NotTo(BeNil())
		Expect(filter.captured.DisableHeaders).To(BeTrue())
		Expect(filter.captured.DisableValueRedaction).To(BeTrue())
		Expect(filter.captured.ExpirationFunc).NotTo(BeNil())
		return filter
	}
	Context("Fixed Window", func() {
		It("can use Limiter", func() {
			filter := testLimiter("fixed")
			Expect(filter.captured.LimiterMiddleware).To(Equal(limiter.FixedWindow{}))
		})
	})
	Context("Sliding Window", func() {
		It("can use Limiter", func() {
			filter := testLimiter("sliding")
			Expect(filter.captured.LimiterMiddleware).To(Equal(limiter.SlidingWindow{}))
		})
	})
	Context("Atomic Fixed Window", func() {
		It("can use Limiter", func() {
			filter := testLimiter("atomic")
			Expect(filter.captured.LimiterMiddleware).To(Equal(limiter.AtomicFixedWindow{}))
		})

		It("recognizes pointer AtomicFixedWindow configured via LimiterConfig", func() {
			Expect(GetContainer().LoadConfigAt(storage, "rays.fiber.servers.primary.limiter")).NotTo(HaveOccurred())
			ptrFilter := &PointerAtomicLimiterPathFilter{}
			AddBeamFor(ptrFilter)
			AddBeamFor(&MiddlewareTestController{})
			GetContainer().EnableScanning()
			err := GetContainer().Initialize()
			Expect(err).NotTo(HaveOccurred())
			Expect(ptrFilter.captured).NotTo(BeNil())
			Expect(ptrFilter.captured.LimiterMiddleware).To(Equal(&limiter.AtomicFixedWindow{}))
		})

		It("warns when AtomicFixedWindow is used with a storage without fiber.IncrementStorage", func() {
			recorder := &logRecorder{}
			GetContainer().WrapLoggingHandler(func(next slog.Handler) slog.Handler {
				return &recordingLogHandler{next: next, recorder: recorder}
			})
			Expect(GetContainer().LoadConfigAt(storage, "rays.fiber.servers.primary.limiter")).NotTo(HaveOccurred())
			nonIncFilter := &NonIncrementAtomicLimiterPathFilter{}
			AddBeamFor(nonIncFilter)
			AddBeamFor(&MiddlewareTestController{})
			GetContainer().EnableScanning()
			err := GetContainer().Initialize()
			Expect(err).NotTo(HaveOccurred())
			Expect(nonIncFilter.captured).NotTo(BeNil())
			_, ok := nonIncFilter.captured.Storage.(fiber.IncrementStorage)
			Expect(ok).To(BeFalse())
			Expect(recorder.hasWarningContaining("does not implement fiber.IncrementStorage")).To(BeTrue())
		})
	})
	Context("Default Window", func() {
		It("can use Limiter", func() {
			testLimiter("")
		})
	})
})
