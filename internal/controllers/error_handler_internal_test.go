package controllers

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("scopeErrorHandler internal edge cases", func() {
	newTestApp := func() *fiber.App {
		return fiber.New(fiber.Config{
			ErrorHandler: func(ctx fiber.Ctx, err error) error {
				if handler := fiber.Locals[fiber.ErrorHandler](ctx, errorHandlerLocalKey{}); handler != nil {
					return handler(ctx, err)
				}
				ctx.Set("X-Error-Source", "fallback")
				return ctx.Status(fiber.StatusTeapot).SendString("fallback:" + err.Error())
			},
		})
	}

	It("clears controller handler and continues chain when leave runs with a nil scope", func() {
		ctrlHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrl:" + err.Error())
		}
		_, leave := scopeErrorHandler(ctrlHandler)

		app := newTestApp()
		app.Use("/nil-scope", func(ctx fiber.Ctx) error {
			fiber.Locals(ctx, errorHandlerLocalKey{}, ctrlHandler)
			return ctx.Next()
		}, leave)
		app.Get("/nil-scope/fail", func(_ fiber.Ctx) error {
			return errors.New("downstream-boom")
		})

		req := httptest.NewRequest(http.MethodGet, "/nil-scope/fail", http.NoBody)
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())

		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("fallback"))
		Expect(string(body)).To(Equal("fallback:downstream-boom"))
	})

	It("restores controller handler in leave when downstream returns nil while preserving enter nil-return fallback", func() {
		ctrlHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrl:" + err.Error())
		}
		enter, leave := scopeErrorHandler(ctrlHandler)

		app := newTestApp()
		// Upstream recover + post-Next logger error middleware outside controller scope
		app.Use("/restore", func(ctx fiber.Ctx) (retErr error) {
			defer func() {
				if r := recover(); r != nil {
					retErr = errors.New("upstream-recovered-panic")
				}
			}()
			if err := ctx.Next(); err != nil {
				return err
			}
			if ctx.Query("loggerFail") == "1" {
				return errors.New("upstream-logger-error")
			}
			return nil
		})
		app.Use("/restore", enter, func(ctx fiber.Ctx) error {
			if err := ctx.Next(); err != nil {
				return err
			}
			if ctx.Query("postPanic") == "1" {
				panic("post-next-panic")
			}
			return nil
		}, leave)
		app.Get("/restore/ok", func(ctx fiber.Ctx) error {
			return ctx.SendString("ok")
		})

		// Post-Next panic after downstream returned nil -> leave already restored ctrlHandler
		req := httptest.NewRequest(http.MethodGet, "/restore/ok?postPanic=1", http.NoBody)
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller"))
		Expect(string(body)).To(Equal("ctrl:upstream-recovered-panic"))

		// Normal nil return from controller -> enter restores fallback so upstream logger error uses fallback
		req = httptest.NewRequest(http.MethodGet, "/restore/ok?loggerFail=1", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("fallback"))
		Expect(string(body)).To(Equal("fallback:upstream-logger-error"))
	})

	It("does not modify another controller's scope or handler selection when leave sees a foreign owner", func() {
		ctrlAHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-a")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrlA:" + err.Error())
		}
		ctrlBHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-b")
			return ctx.Status(fiber.StatusConflict).SendString("ctrlB:" + err.Error())
		}
		enterA, _ := scopeErrorHandler(ctrlAHandler)
		_, leaveB := scopeErrorHandler(ctrlBHandler)

		var scopeSeen *errorHandlerScope
		app := newTestApp()
		app.Use("/foreign", enterA, func(ctx fiber.Ctx) error {
			scopeSeen = fiber.Locals[*errorHandlerScope](ctx, errorHandlerScopeKey{})
			return ctx.Next()
		}, leaveB, func(_ fiber.Ctx) error {
			return errors.New("ctrl-a-boom")
		})

		req := httptest.NewRequest(http.MethodGet, "/foreign/test", http.NoBody)
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())

		Expect(scopeSeen).NotTo(BeNil())
		Expect(scopeSeen.left).To(BeFalse())
		Expect(scopeSeen.downstreamErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:ctrl-a-boom"))
	})

	It("distinguishes middleware panics from downstream panics when recovered upstream", func() {
		ctrlAHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-a")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrlA:" + err.Error())
		}
		ctrlBHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-b")
			return ctx.Status(fiber.StatusConflict).SendString("ctrlB:" + err.Error())
		}
		enterA, leaveA := scopeErrorHandler(ctrlAHandler)
		enterB, leaveB := scopeErrorHandler(ctrlBHandler)

		app := newTestApp()
		// Upstream recover middleware outside both controllers
		app.Use("/panic-flow", func(ctx fiber.Ctx) (retErr error) {
			defer func() {
				if r := recover(); r != nil {
					retErr = errors.New("upstream-recovered")
				}
			}()
			return ctx.Next()
		})
		app.Use("/panic-flow", enterA, func(ctx fiber.Ctx) error {
			err := ctx.Next()
			if err != nil && ctx.Query("mwPanicOnErr") == "1" {
				panic("mw-panic-after-downstream-err")
			}
			return err
		}, leaveA)
		app.Get("/panic-flow/ctrl-b-err", enterB, func(_ fiber.Ctx) error {
			return errors.New("ctrl-b-err")
		}, leaveB)
		app.Get("/panic-flow/ctrl-b-panic", enterB, func(_ fiber.Ctx) error {
			panic("ctrl-b-panic")
		}, leaveB)
		app.Get("/panic-flow/fallback-panic", func(_ fiber.Ctx) error {
			panic("fallback-panic")
		})

		// Middleware panics after downstream returned an error -> selects controller-a
		req := httptest.NewRequest(http.MethodGet, "/panic-flow/ctrl-b-err?mwPanicOnErr=1", http.NoBody)
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:upstream-recovered"))

		// Downstream controller-b panics -> preserves controller-b
		req = httptest.NewRequest(http.MethodGet, "/panic-flow/ctrl-b-panic", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(string(body)).To(Equal("ctrlB:upstream-recovered"))

		// Downstream route without handler panics -> preserves server fallback
		req = httptest.NewRequest(http.MethodGet, "/panic-flow/fallback-panic", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("fallback"))
		Expect(string(body)).To(Equal("fallback:upstream-recovered"))
	})
})
