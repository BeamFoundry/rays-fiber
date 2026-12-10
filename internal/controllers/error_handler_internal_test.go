package controllers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"

	"github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/valyala/fasthttp"
)

type uncomparableTestError struct {
	tags []string
}

func (e uncomparableTestError) Error() string {
	return "uncomparable"
}

type ifaceDetailTestError struct {
	detail any
}

func (e ifaceDetailTestError) Error() string {
	return "iface-detail"
}

type customIsUncomparableError struct {
	tags []string
}

func (e customIsUncomparableError) Error() string {
	return "custom-is-uncomparable"
}

func (e customIsUncomparableError) Is(target error) bool {
	other, ok := target.(customIsUncomparableError)
	return ok && slices.Equal(e.tags, other.tags)
}

type nilUnwrapTestError struct{}

func (nilUnwrapTestError) Error() string {
	return "nil-unwrap"
}

func (nilUnwrapTestError) Unwrap() error {
	return nil
}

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
		_, leave, _ := scopeErrorHandler(ctrlHandler)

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
		enter, leave, wrap := scopeErrorHandler(ctrlHandler)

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
		app.Use("/restore", enter, wrap(func(ctx fiber.Ctx) error {
			if err := ctx.Next(); err != nil {
				return err
			}
			if ctx.Query("postPanic") == "1" {
				panic("post-next-panic")
			}
			return nil
		}), leave)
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
		enterA, _, _ := scopeErrorHandler(ctrlAHandler)
		_, leaveB, _ := scopeErrorHandler(ctrlBHandler)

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
		Expect(scopeSeen.downstreamErrs).To(BeEmpty())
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
		enterA, leaveA, wrapA := scopeErrorHandler(ctrlAHandler)
		enterB, leaveB, wrapB := scopeErrorHandler(ctrlBHandler)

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
		app.Use("/panic-flow", enterA, wrapA(func(ctx fiber.Ctx) error {
			err := ctx.Next()
			if err != nil && ctx.Query("mwPanicOnErr") == "1" {
				panic("mw-panic-after-downstream-err")
			}
			return err
		}), leaveA)
		app.Get("/panic-flow/ctrl-b-err", enterB, wrapB(func(_ fiber.Ctx) error {
			return errors.New("ctrl-b-err")
		}), leaveB)
		app.Get("/panic-flow/ctrl-b-panic", enterB, wrapB(func(_ fiber.Ctx) error {
			panic("ctrl-b-panic")
		}), leaveB)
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

	It("clears downstreamPanicked across middleware boundaries after inner recovery", func() {
		ctrlAHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-a")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrlA:" + err.Error())
		}
		ctrlBHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-b")
			return ctx.Status(fiber.StatusConflict).SendString("ctrlB:" + err.Error())
		}
		enterA, leaveA, wrapA := scopeErrorHandler(ctrlAHandler)
		enterB, leaveB, wrapB := scopeErrorHandler(ctrlBHandler)

		app := newTestApp()
		// Upstream recover + post-Next logger error middleware outside controller-a
		app.Use("/boundary", func(ctx fiber.Ctx) (retErr error) {
			defer func() {
				if r := recover(); r != nil {
					retErr = errors.New("upstream-recovered")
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
		// Controller A with two middlewares: outer mwA1 + inner recovering mwA2
		mwA1 := wrapA(func(ctx fiber.Ctx) error {
			err := ctx.Next()
			switch ctx.Query("outerAction") {
			case "replace":
				return errors.New("outer-distinct-err")
			case "panic":
				panic("outer-new-panic")
			default:
				return err
			}
		})
		mwA2 := wrapA(func(ctx fiber.Ctx) (retErr error) {
			defer func() {
				if r := recover(); r != nil {
					if ctx.Query("swallow") == "1" {
						retErr = nil
					} else {
						retErr = errors.New("recovered-downstream-panic")
					}
				}
			}()
			return ctx.Next()
		})
		app.Use("/boundary", enterA, mwA1, mwA2, leaveA)
		app.Get("/boundary/ctrl-b-panic", enterB, wrapB(func(_ fiber.Ctx) error {
			panic("ctrl-b-panic")
		}), leaveB)

		// 1. mwA2 recovers controller B's panic and mwA1 propagates it -> preserves controller B
		req := httptest.NewRequest(http.MethodGet, "/boundary/ctrl-b-panic", http.NoBody)
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(string(body)).To(Equal("ctrlB:recovered-downstream-panic"))

		// 2. mwA2 recovers controller B's panic and mwA1 returns a distinct error -> selects controller A
		req = httptest.NewRequest(http.MethodGet, "/boundary/ctrl-b-panic?outerAction=replace", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:outer-distinct-err"))

		// 3. mwA2 recovers controller B's panic and mwA1 raises a new panic -> selects controller A
		req = httptest.NewRequest(http.MethodGet, "/boundary/ctrl-b-panic?outerAction=panic", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:upstream-recovered"))

		// 4. mwA2 swallows controller B's panic (returns nil) and mwA1 returns a fresh error -> selects controller A
		req = httptest.NewRequest(http.MethodGet, "/boundary/ctrl-b-panic?swallow=1&outerAction=replace", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:outer-distinct-err"))

		// 5. mwA2 swallows controller B's panic (returns nil) and mwA1 raises a new panic -> selects controller A
		req = httptest.NewRequest(http.MethodGet, "/boundary/ctrl-b-panic?swallow=1&outerAction=panic", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:upstream-recovered"))

		// 6. mwA2 swallows controller B's panic (returns nil) and mwA1 returns nil -> upstream logger error uses fallback
		req = httptest.NewRequest(http.MethodGet, "/boundary/ctrl-b-panic?swallow=1&loggerFail=1", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("fallback"))
		Expect(string(body)).To(Equal("fallback:upstream-logger-error"))
	})

	It("updates error handler ownership before an enclosing logger middleware consumes a replacement error", func() {
		ctrlAHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-a")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrlA:" + err.Error())
		}
		ctrlBHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-b")
			return ctx.Status(fiber.StatusConflict).SendString("ctrlB:" + err.Error())
		}
		enterA, leaveA, wrapA := scopeErrorHandler(ctrlAHandler)
		enterB, leaveB, wrapB := scopeErrorHandler(ctrlBHandler)

		app := newTestApp()
		// Mimics Fiber's logger middleware: invokes app.ErrorHandler before returning nil.
		loggerA := wrapA(func(ctx fiber.Ctx) error {
			err := ctx.Next()
			if err != nil {
				return ctx.App().ErrorHandler(ctx, err)
			}
			if ctx.Query("loggerErr") == "1" {
				return errors.New("logger-own-err")
			}
			return nil
		})
		replacerA := wrapA(func(ctx fiber.Ctx) error {
			err := ctx.Next()
			switch ctx.Query("action") {
			case "replace":
				return errors.New("ctrl-a-replacement")
			case "replace-equal-uncomp":
				return uncomparableTestError{tags: []string{"b"}}
			case "replace-equal-iface":
				return ifaceDetailTestError{detail: []string{"b"}}
			case "wrap":
				return fmt.Errorf("A-wrap: %w", err)
			case "swallow":
				return nil
			default:
				return err
			}
		})
		app.Use("/logger-scope", enterA, loggerA, replacerA, leaveA)
		app.Get("/logger-scope/fail", enterB, wrapB(func(ctx fiber.Ctx) error {
			switch ctx.Query("errKind") {
			case "uncomparable":
				return uncomparableTestError{tags: []string{"b"}}
			case "iface-uncomparable":
				return ifaceDetailTestError{detail: []string{"b"}}
			case "custom-is-uncomp":
				return customIsUncomparableError{tags: []string{"b"}}
			default:
				return errors.New("ctrl-b-err")
			}
		}), leaveB)

		// Unchanged downstream error -> logger invokes controller B's handler
		req := httptest.NewRequest(http.MethodGet, "/logger-scope/fail", http.NoBody)
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(string(body)).To(Equal("ctrlB:ctrl-b-err"))

		// Unchanged uncomparable struct error -> preserves controller B's handler without panicking
		req = httptest.NewRequest(http.MethodGet, "/logger-scope/fail?errKind=uncomparable", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(string(body)).To(Equal("ctrlB:uncomparable"))

		// Unchanged interface-field uncomparable error -> preserves controller B's handler without panicking
		req = httptest.NewRequest(http.MethodGet, "/logger-scope/fail?errKind=iface-uncomparable", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(string(body)).To(Equal("ctrlB:iface-detail"))

		// Replacing an uncomparable downstream error with a separately allocated equal value -> selects controller A
		req = httptest.NewRequest(http.MethodGet, "/logger-scope/fail?errKind=uncomparable&action=replace-equal-uncomp", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:uncomparable"))

		// Replacing an interface-field uncomparable error with a separately allocated equal value -> selects controller A
		req = httptest.NewRequest(http.MethodGet, "/logger-scope/fail?errKind=iface-uncomparable&action=replace-equal-iface", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:iface-detail"))

		// Wrapping an uncomparable error with custom Is -> preserves controller B via custom Is traversal
		req = httptest.NewRequest(http.MethodGet, "/logger-scope/fail?errKind=custom-is-uncomp&action=wrap", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(string(body)).To(Equal("ctrlB:A-wrap: custom-is-uncomparable"))

		// Replacing an uncomparable downstream error -> selects controller A without panicking in errors.Is
		req = httptest.NewRequest(http.MethodGet, "/logger-scope/fail?errKind=iface-uncomparable&action=replace", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:ctrl-a-replacement"))

		// Replacement error -> wrapA selects controller A BEFORE logger runs ErrorHandler
		req = httptest.NewRequest(http.MethodGet, "/logger-scope/fail?action=replace", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:ctrl-a-replacement"))

		// Swallowed downstream error followed by outer middleware error -> selects controller A
		req = httptest.NewRequest(http.MethodGet, "/logger-scope/fail?action=swallow&loggerErr=1", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:logger-own-err"))
	})

	It("preserves per-error handlers and clean scope inheritance across RestartRouting", func() {
		ctrlAHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-a")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrlA:" + err.Error())
		}
		ctrlBHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-b")
			return ctx.Status(fiber.StatusConflict).SendString("ctrlB:" + err.Error())
		}
		ctrlCHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-c")
			return ctx.Status(fiber.StatusBadGateway).SendString("ctrlC:" + err.Error())
		}
		enterA, leaveA, wrapA := scopeErrorHandler(ctrlAHandler)
		enterB, leaveB, wrapB := scopeErrorHandler(ctrlBHandler)
		enterC, leaveC, wrapC := scopeErrorHandler(ctrlCHandler)

		app := newTestApp()
		loggerA := wrapA(func(ctx fiber.Ctx) error {
			err := ctx.Next()
			if err != nil {
				return ctx.App().ErrorHandler(ctx, err)
			}
			return nil
		})
		rerouterA := wrapA(func(ctx fiber.Ctx) error {
			bErr := ctx.Next()
			if bErr != nil {
				target := ctx.Query("target")
				if target == "" {
					target = "/reroute-c/fail"
				}
				ctx.Path(target)
				cErr := ctx.RestartRouting()
				switch ctx.Query("return") {
				case "b":
					return bErr
				case "a":
					return errors.New("ctrl-a-override")
				default:
					return cErr
				}
			}
			return nil
		})
		app.Use("/reroute-a", enterA, loggerA, rerouterA, leaveA)
		app.Get("/reroute-a/b", enterB, wrapB(func(_ fiber.Ctx) error {
			return errors.New("ctrl-b-err")
		}), leaveB)
		app.Use("/reroute-c", enterC, wrapC(func(ctx fiber.Ctx) error {
			if ctx.Path() == "/reroute-c/fail" {
				return errors.New("ctrl-c-err")
			}
			return ctx.Next()
		}), leaveC)
		app.Get("/reroute-c/unscoped", func(_ fiber.Ctx) error {
			return errors.New("unscoped-err")
		})

		// 1. Reroute to C (fails in C), forward C's error -> selects controller C.
		req := httptest.NewRequest(http.MethodGet, "/reroute-a/b", http.NoBody)
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusBadGateway))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-c"))
		Expect(string(body)).To(Equal("ctrlC:ctrl-c-err"))

		// 2. Reroute to C (fails in C), return saved B error -> selects controller B.
		req = httptest.NewRequest(http.MethodGet, "/reroute-a/b?return=b", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(string(body)).To(Equal("ctrlB:ctrl-b-err"))

		// 3. Reroute to C (fails in C), return new A error -> selects controller A.
		req = httptest.NewRequest(http.MethodGet, "/reroute-a/b?return=a", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:ctrl-a-override"))

		// 4. Reroute to C -> leaveC -> unscoped route fails, forward unscoped error -> uses global fallback (not B).
		req = httptest.NewRequest(http.MethodGet, "/reroute-a/b?target=/reroute-c/unscoped", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("fallback"))
		Expect(string(body)).To(Equal("fallback:unscoped-err"))

		// 5. Reroute to C -> leaveC -> unscoped route fails, return saved B error -> selects controller B.
		req = httptest.NewRequest(http.MethodGet, "/reroute-a/b?target=/reroute-c/unscoped&return=b", http.NoBody)
		resp, err = app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(string(body)).To(Equal("ctrlB:ctrl-b-err"))
	})

	It("clears downstreamPanicked for wrapped func(fiber.Req, fiber.Res, func()) endpoints", func() {
		ctrlAHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-a")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrlA:" + err.Error())
		}
		ctrlBHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-b")
			return ctx.Status(fiber.StatusConflict).SendString("ctrlB:" + err.Error())
		}
		enterA, leaveA, wrapA := scopeErrorHandler(ctrlAHandler)
		enterB, leaveB, wrapB := scopeErrorHandler(ctrlBHandler)

		var recovered any
		var outerNextErr error
		recoverEndpoint, ok := adaptToFiberHandler(func(_ fiber.Req, _ fiber.Res, next func()) {
			defer func() {
				recovered = recover()
			}()
			next()
		})
		Expect(ok).To(BeTrue())

		app := newTestApp()
		outerA := wrapA(func(ctx fiber.Ctx) error {
			outerNextErr = ctx.Next()
			return errors.New("outer-a-err")
		})
		app.Use("/expr-recover", enterA, outerA, wrapA(recoverEndpoint), leaveA)
		app.Get("/expr-recover/panic", enterB, wrapB(func(_ fiber.Ctx) error {
			panic("ctrl-b-panic")
		}), leaveB)

		req := httptest.NewRequest(http.MethodGet, "/expr-recover/panic", http.NoBody)
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		Expect(recovered).To(Equal("ctrl-b-panic"))
		Expect(outerNextErr).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:outer-a-err"))
	})

	It("prefers an exact error match over a later cause match and handles uncomparable errors", func() {
		sentinel := errors.New("sentinel")
		wrappedB := fmt.Errorf("B: %w", sentinel)

		ctrlAHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-a")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrlA:" + err.Error())
		}
		ctrlBHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-b")
			return ctx.Status(fiber.StatusConflict).SendString("ctrlB:" + err.Error())
		}
		ctrlCHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-c")
			return ctx.Status(fiber.StatusBadGateway).SendString("ctrlC:" + err.Error())
		}
		enterA, leaveA, wrapA := scopeErrorHandler(ctrlAHandler)
		enterB, leaveB, wrapB := scopeErrorHandler(ctrlBHandler)
		enterC, leaveC, wrapC := scopeErrorHandler(ctrlCHandler)

		app := newTestApp()
		loggerA := wrapA(func(ctx fiber.Ctx) error {
			err := ctx.Next()
			if err != nil {
				return ctx.App().ErrorHandler(ctx, err)
			}
			return nil
		})
		rerouterA := wrapA(func(ctx fiber.Ctx) error {
			bErr := ctx.Next()
			if bErr != nil {
				ctx.Path("/cause-c")
				cErr := ctx.RestartRouting()
				switch ctx.Query("return") {
				case "b":
					return bErr
				case "wrapped-c":
					return fmt.Errorf("A-wrap: %w", cErr)
				default:
					return cErr
				}
			}
			return nil
		})
		app.Use("/cause-a", enterA, loggerA, rerouterA, leaveA)
		app.Get("/cause-a/b", enterB, wrapB(func(_ fiber.Ctx) error {
			return wrappedB
		}), leaveB)
		app.Get("/cause-c", enterC, wrapC(func(_ fiber.Ctx) error {
			return sentinel
		}), leaveC)

		// Returning saved wrappedB must match B exactly instead of matching C's sentinel cause.
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/cause-a/b?return=b", http.NoBody))
		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))

		// Returning C's sentinel selects C.
		resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/cause-a/b", http.NoBody))
		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusBadGateway))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-c"))

		// Returning a newly wrapped error falls back to errors.Is cause matching (selects C).
		resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/cause-a/b?return=wrapped-c", http.NoBody))
		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusBadGateway))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-c"))

		// Uncomparable errors preserve provenance, do not panic, and support custom Is & Unwrap chains.
		var u1 error = uncomparableTestError{tags: []string{"a"}}
		var u1Fresh error = uncomparableTestError{tags: []string{"a"}}
		var i1 error = ifaceDetailTestError{detail: []string{"a"}}
		var i1Fresh error = ifaceDetailTestError{detail: []string{"a"}}
		var c1 error = customIsUncomparableError{tags: []string{"a"}}
		var c1Equal error = customIsUncomparableError{tags: []string{"a"}}
		var c2 error = customIsUncomparableError{tags: []string{"b"}}

		Expect(sameError(u1, u1)).To(BeTrue())
		Expect(sameError(u1, u1Fresh)).To(BeFalse())
		Expect(sameError(i1, i1)).To(BeTrue())
		Expect(sameError(i1, i1Fresh)).To(BeFalse())
		Expect(matchesError(u1, u1)).To(BeTrue())
		Expect(matchesError(u1, u1Fresh)).To(BeFalse())
		Expect(matchesError(i1, i1Fresh)).To(BeFalse())
		Expect(matchesError(fmt.Errorf("wrap: %w", c1), c1Equal)).To(BeTrue())
		Expect(matchesError(errors.Join(errors.New("other"), c1), c1Equal)).To(BeTrue())
		Expect(matchesError(errors.Join(errors.New("other"), c2), c1Equal)).To(BeFalse())
		Expect(matchesError(nilUnwrapTestError{}, c1)).To(BeFalse())
	})

	It("attributes recovered RestartRouting panics returning a new error to A while preserving B on unhandled panics", func() {
		ctrlAHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-a")
			return ctx.Status(fiber.StatusUnprocessableEntity).SendString("ctrlA:" + err.Error())
		}
		ctrlBHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-b")
			return ctx.Status(fiber.StatusConflict).SendString("ctrlB:" + err.Error())
		}
		ctrlCHandler := func(ctx fiber.Ctx, err error) error {
			ctx.Set("X-Error-Source", "controller-c")
			return ctx.Status(fiber.StatusBadGateway).SendString("ctrlC:" + err.Error())
		}
		enterA, leaveA, wrapA := scopeErrorHandler(ctrlAHandler)
		enterB, leaveB, wrapB := scopeErrorHandler(ctrlBHandler)
		enterC, leaveC, wrapC := scopeErrorHandler(ctrlCHandler)

		app := newTestApp()
		app.Use("/rr-panic", func(ctx fiber.Ctx) (retErr error) {
			defer func() {
				if r := recover(); r != nil {
					retErr = errors.New("upstream-recovered")
				}
			}()
			return ctx.Next()
		})
		var recoveredB any
		var rerouteBErr, rerouteCErr error
		app.Get("/rr-panic/a", enterA, wrapA(func(ctx fiber.Ctx) (retErr error) {
			if ctx.Query("recover") == "1" {
				defer func() {
					if r := recover(); r != nil {
						retErr = errors.New("a-recovered-err")
					}
				}()
			}
			if ctx.Query("thenChildAndPanic") == "1" {
				func() {
					defer func() { recoveredB = recover() }()
					ctx.Path("/rr-panic-b")
					rerouteBErr = ctx.RestartRouting()
				}()
				ctx.Path("/rr-panic-c")
				rerouteCErr = ctx.RestartRouting()
				panic("a-later-panic")
			}
			ctx.Path("/rr-panic-b")
			return ctx.RestartRouting()
		}), leaveA)
		app.Get("/rr-panic-b", enterB, wrapB(func(_ fiber.Ctx) error {
			panic("b-boom")
		}), leaveB)
		app.Get("/rr-panic-c", enterC, wrapC(func(ctx fiber.Ctx) error {
			return ctx.SendString("c-ok")
		}), leaveC)

		// Unhandled panic from B propagates out of A -> preserves B's error handler.
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/rr-panic/a", http.NoBody))
		Expect(err).NotTo(HaveOccurred())
		body, readErr := io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusConflict))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-b"))
		Expect(string(body)).To(Equal("ctrlB:upstream-recovered"))

		// Recovered panic in A returning a new error -> selects A's error handler.
		resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/rr-panic/a?recover=1", http.NoBody))
		Expect(err).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:a-recovered-err"))

		// Recovered B panic followed by normal child C return and later panic in A -> selects A's error handler.
		resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/rr-panic/a?thenChildAndPanic=1", http.NoBody))
		Expect(err).NotTo(HaveOccurred())
		Expect(recoveredB).To(Equal("b-boom"))
		Expect(rerouteBErr).NotTo(HaveOccurred())
		Expect(rerouteCErr).NotTo(HaveOccurred())
		body, readErr = io.ReadAll(resp.Body)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(fiber.StatusUnprocessableEntity))
		Expect(resp.Header.Get("X-Error-Source")).To(Equal("controller-a"))
		Expect(string(body)).To(Equal("ctrlA:upstream-recovered"))
	})

	It("adapts supported endpoint signatures and leaves nil, net/http, or unsupported values unwrapped", func() {
		_, ok := adaptToFiberHandler(nil)
		Expect(ok).To(BeFalse())
		_, ok = adaptToFiberHandler("unsupported")
		Expect(ok).To(BeFalse())
		_, ok = adaptToFiberHandler(fiber.Handler(nil))
		Expect(ok).To(BeFalse())
		_, ok = adaptToFiberHandler(http.HandlerFunc(nil))
		Expect(ok).To(BeFalse())
		_, ok = adaptToFiberHandler(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
		Expect(ok).To(BeFalse())
		_, ok = adaptToFiberHandler(func(_ http.ResponseWriter, _ *http.Request) {})
		Expect(ok).To(BeFalse())
		_, ok = adaptToFiberHandler((func(fiber.Req, fiber.Res))(nil))
		Expect(ok).To(BeFalse())
		_, ok = adaptToFiberHandler(fasthttp.RequestHandler(nil))
		Expect(ok).To(BeFalse())

		app := newTestApp()
		mount := func(path string, rh any, nextHandlers ...fiber.Handler) {
			adapted, adaptedOK := adaptToFiberHandler(rh)
			Expect(adaptedOK).To(BeTrue(), "expected %T to adapt", rh)
			handlers := make([]any, 0, 1+len(nextHandlers))
			handlers = append(handlers, adapted)
			for _, nh := range nextHandlers {
				handlers = append(handlers, nh)
			}
			app.Get(path, handlers[0], handlers[1:]...)
		}

		downstreamOK := func(ctx fiber.Ctx) error {
			return ctx.SendString("next-ok")
		}

		var canonicalVoidErr, exprVoidErr, exprNtVoidErr, exprNtErrVoidOKErr, exprNtErrVoidArgErr error

		mount("/canonical", func(ctx fiber.Ctx) error { return ctx.SendString("ok") })
		mount("/canonical-void", func(ctx fiber.Ctx) { canonicalVoidErr = ctx.SendString("ok") })
		mount("/expr", func(_ fiber.Req, res fiber.Res) error { return res.SendString("ok") })
		mount("/expr-void", func(_ fiber.Req, res fiber.Res) { exprVoidErr = res.SendString("ok") })
		mount("/expr-nt-ok", func(_ fiber.Req, _ fiber.Res, next func() error) error { return next() }, downstreamOK)
		mount("/expr-nt-err", func(_ fiber.Req, _ fiber.Res, _ func() error) error { return errors.New("expr-nt-err") })
		mount("/expr-nt-void", func(_ fiber.Req, _ fiber.Res, next func() error) { exprNtVoidErr = next() }, downstreamOK)
		mount("/expr-nt-no-ok", func(_ fiber.Req, _ fiber.Res, next func()) error { next(); return nil }, downstreamOK)
		mount("/expr-nt-no-err", func(_ fiber.Req, _ fiber.Res, _ func()) error { return errors.New("expr-nt-no-err") })
		mount("/expr-nt-no-void", func(_ fiber.Req, _ fiber.Res, next func()) { next() }, downstreamOK)
		mount("/expr-nt-err-ok", func(_ fiber.Req, _ fiber.Res, next func(error) error) error { return next(nil) }, downstreamOK)
		mount("/expr-nt-err-arg", func(_ fiber.Req, _ fiber.Res, next func(error) error) error { return next(errors.New("arg-err")) })
		mount("/expr-nt-err-void-ok", func(_ fiber.Req, _ fiber.Res, next func(error) error) { exprNtErrVoidOKErr = next(nil) }, downstreamOK)
		mount("/expr-nt-err-void-arg", func(_ fiber.Req, _ fiber.Res, next func(error) error) {
			exprNtErrVoidArgErr = next(errors.New("arg-err"))
		})
		mount("/expr-nt-err-no-ok", func(_ fiber.Req, _ fiber.Res, next func(error)) error { next(nil); return nil }, downstreamOK)
		mount("/expr-nt-err-no-arg", func(_ fiber.Req, _ fiber.Res, next func(error)) error { next(errors.New("arg-err")); return nil })
		mount("/expr-nt-err-no-void-ok", func(_ fiber.Req, _ fiber.Res, next func(error)) { next(nil) }, downstreamOK)
		mount("/expr-nt-err-no-void-arg", func(_ fiber.Req, _ fiber.Res, next func(error)) { next(errors.New("arg-err")) })
		mount("/fasthttp", fasthttp.RequestHandler(func(ctx *fasthttp.RequestCtx) { ctx.SetBodyString("ok") }))
		mount("/fasthttp-err", func(ctx *fasthttp.RequestCtx) error { ctx.SetBodyString("ok"); return nil })

		terminalOKPaths := []string{
			"/canonical", "/canonical-void", "/expr", "/expr-void",
			"/fasthttp", "/fasthttp-err",
		}
		for _, p := range terminalOKPaths {
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, p, http.NoBody))
			Expect(err).NotTo(HaveOccurred(), "path %s", p)
			Expect(resp.StatusCode).To(Equal(fiber.StatusOK), "path %s", p)
			body, readErr := io.ReadAll(resp.Body)
			Expect(readErr).NotTo(HaveOccurred(), "path %s", p)
			Expect(string(body)).To(Equal("ok"), "path %s", p)
		}

		continuationOKPaths := []string{
			"/expr-nt-ok", "/expr-nt-void", "/expr-nt-no-ok", "/expr-nt-no-void",
			"/expr-nt-err-ok", "/expr-nt-err-void-ok", "/expr-nt-err-no-ok", "/expr-nt-err-no-void-ok",
		}
		for _, p := range continuationOKPaths {
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, p, http.NoBody))
			Expect(err).NotTo(HaveOccurred(), "path %s", p)
			Expect(resp.StatusCode).To(Equal(fiber.StatusOK), "path %s", p)
			body, readErr := io.ReadAll(resp.Body)
			Expect(readErr).NotTo(HaveOccurred(), "path %s", p)
			Expect(string(body)).To(Equal("next-ok"), "path %s", p)
		}

		errPaths := []string{
			"/expr-nt-err", "/expr-nt-no-err",
			"/expr-nt-err-arg", "/expr-nt-err-void-arg",
			"/expr-nt-err-no-arg", "/expr-nt-err-no-void-arg",
		}
		for _, p := range errPaths {
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, p, http.NoBody))
			Expect(err).NotTo(HaveOccurred(), "path %s", p)
			Expect(resp.StatusCode).To(Equal(fiber.StatusTeapot), "path %s", p)
		}

		Expect(canonicalVoidErr).NotTo(HaveOccurred())
		Expect(exprVoidErr).NotTo(HaveOccurred())
		Expect(exprNtVoidErr).NotTo(HaveOccurred())
		Expect(exprNtErrVoidOKErr).NotTo(HaveOccurred())
		Expect(exprNtErrVoidArgErr).To(MatchError("arg-err"))
	})
})
