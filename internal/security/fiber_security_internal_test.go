package security

import (
	"net/http"

	"github.com/gofiber/fiber/v3"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/valyala/fasthttp"
)

var _ = Describe("FiberSecurityHandler TLS", func() {
	It("returns TLSConnectionState correctly", func() {
		// 1. When ctx.RequestCtx() exists (non-TLS connection)
		app := fiber.New()
		ctx := app.AcquireCtx(&fasthttp.RequestCtx{})
		defer app.ReleaseCtx(ctx)

		handler := FiberSecurityHandler{}.New(ctx)
		Expect(handler.TLSConnectionState()).To(BeNil())

		// 2. When ctx is nil
		handlerNil := &FiberSecurityHandler{}
		Expect(handlerNil.TLSConnectionState()).To(BeNil())
	})

	It("reads present, empty, and missing cookies directly from fasthttp", func() {
		app := fiber.New()
		fctx := &fasthttp.RequestCtx{}
		fctx.Request.Header.SetCookie("token", "abc123")
		fctx.Request.Header.SetCookie("empty", "")
		ctx := app.AcquireCtx(fctx)
		defer app.ReleaseCtx(ctx)

		handler := FiberSecurityHandler{}.New(ctx)

		c, err := handler.Cookie("token")
		Expect(err).NotTo(HaveOccurred())
		Expect(c.Name).To(Equal("token"))
		Expect(c.Value).To(Equal("abc123"))

		emptyCookie, err := handler.Cookie("empty")
		Expect(err).NotTo(HaveOccurred())
		Expect(emptyCookie.Name).To(Equal("empty"))
		Expect(emptyCookie.Value).To(BeEmpty())

		missing, err := handler.Cookie("missing")
		Expect(err).To(MatchError(http.ErrNoCookie))
		Expect(missing).To(BeNil())
	})
})
