package controllers_test

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"

	f "github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/valyala/fasthttp"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/lang"
	. "github.com/BeamFoundry/rays/pkg/testing"
	. "github.com/BeamFoundry/rays/pkg/util"

	. "github.com/BeamFoundry/rays-fiber/internal/controllers"
)

var (
	errBoom     = errors.New("boom")
	httpHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "Hello World!")
	})
)

type FunErr = func(error)

type FunErrErr = func(error) error

type TestMethod struct {
	_ string
}

func (this *TestMethod) Canonical(_ struct{}, _ f.Ctx) error { return nil }

func (this *TestMethod) CanonicalStrict(_ f.Ctx) error { return nil }

func (this *TestMethod) CanonicalVoid(_ struct{}, _ f.Ctx) {}

func (this *TestMethod) CanonicalVoidStrict(_ f.Ctx) {}

func (this *TestMethod) Expr(_ struct{}, _ f.Req, _ f.Res) error { return nil }

func (this *TestMethod) ExprStrict(_ f.Req, _ f.Res) error { return nil }

func (this *TestMethod) ExprVoid(_ struct{}, _ f.Req, _ f.Res) {}

func (this *TestMethod) ExprVoidStrict(_ f.Req, _ f.Res) {}

func (this *TestMethod) ExprNt(_ struct{}, _ f.Req, _ f.Res, _ func() error) error { return nil }

func (this *TestMethod) ExprNtStrict(_ f.Req, _ f.Res, _ func() error) error { return nil }

func (this *TestMethod) ExprNtVoid(_ struct{}, _ f.Req, _ f.Res, _ func() error) {}

func (this *TestMethod) ExprNtVoidStrict(_ f.Req, _ f.Res, _ func() error) {}

func (this *TestMethod) ExprNtNo(_ struct{}, _ f.Req, _ f.Res, _ func()) error { return nil }

func (this *TestMethod) ExprNtNoStrict(_ f.Req, _ f.Res, _ func()) error { return nil }

func (this *TestMethod) ExprNtNoVoid(_ struct{}, _ f.Req, _ f.Res, _ func()) {}

func (this *TestMethod) ExprNtNoVoidStrict(_ f.Req, _ f.Res, _ func()) {}

func (this *TestMethod) ExprNtErr(_ struct{}, _ f.Req, _ f.Res, _ FunErrErr) error { return nil }

func (this *TestMethod) ExprNtErrStrict(_ f.Req, _ f.Res, _ FunErrErr) error { return nil }

func (this *TestMethod) ExprNtErrVoid(_ struct{}, _ f.Req, _ f.Res, _ FunErrErr) {}

func (this *TestMethod) ExprNtErrVoidStrict(_ f.Req, _ f.Res, _ FunErrErr) {}

func (this *TestMethod) ExprNtErrNo(_ struct{}, _ f.Req, _ f.Res, _ FunErr) error { return nil }

func (this *TestMethod) ExprNtErrNoStrict(_ f.Req, _ f.Res, _ FunErr) error { return nil }

func (this *TestMethod) ExprNtErrNoVoid(_ struct{}, _ f.Req, _ f.Res, _ FunErr) {}

func (this *TestMethod) ExprNtErrNoVoidStrict(_ f.Req, _ f.Res, _ FunErr) {}

func (this *TestMethod) HttpHandlerFunc(_ struct{}) http.HandlerFunc { return httpHandler }

func (this *TestMethod) HttpHandlerFuncStrict() http.HandlerFunc { return httpHandler }

func (this *TestMethod) HttpHandler(_ struct{}) http.Handler { return httpHandler }

func (this *TestMethod) HttpHandlerStrict() http.Handler { return httpHandler }

func (this *TestMethod) HttpFunc(_ struct{}, _ http.ResponseWriter, _ *http.Request) {}

func (this *TestMethod) HttpFuncStrict(_ http.ResponseWriter, _ *http.Request) {}

func (this *TestMethod) Fasthttp(_ struct{}, _ *fasthttp.RequestCtx) {}

func (this *TestMethod) FasthttpStrict(_ *fasthttp.RequestCtx) {}

func (this *TestMethod) FasthttpErr(_ struct{}, _ *fasthttp.RequestCtx) error { return nil }

func (this *TestMethod) FasthttpErrStrict(_ *fasthttp.RequestCtx) error { return nil }

func (this *TestMethod) CanonicalFactory(_ struct{}) f.Handler {
	return func(_ f.Ctx) error { return nil }
}

func (this *TestMethod) CanonicalVoidFactory(_ struct{}) func(f.Ctx) {
	return func(_ f.Ctx) {}
}

func (this *TestMethod) ExprFactory(_ struct{}) func(f.Req, f.Res) error {
	return func(_ f.Req, _ f.Res) error { return nil }
}

func (this *TestMethod) ExprVoidFactory(_ struct{}) func(f.Req, f.Res) {
	return func(_ f.Req, _ f.Res) {}
}

func (this *TestMethod) ExprNtFactory(_ struct{}) func(f.Req, f.Res, func() error) error {
	return func(_ f.Req, _ f.Res, _ func() error) error { return nil }
}

func (this *TestMethod) ExprNtVoidFactory(_ struct{}) func(f.Req, f.Res, func() error) {
	return func(_ f.Req, _ f.Res, _ func() error) {}
}

func (this *TestMethod) ExprNtNoFactory(_ struct{}) func(f.Req, f.Res, func()) error {
	return func(_ f.Req, _ f.Res, _ func()) error { return nil }
}

func (this *TestMethod) ExprNtNoVoidFactory(_ struct{}) func(f.Req, f.Res, func()) {
	return func(_ f.Req, _ f.Res, _ func()) {}
}

func (this *TestMethod) ExprNtErrFactory(_ struct{}) func(f.Req, f.Res, FunErrErr) error {
	return func(_ f.Req, _ f.Res, _ FunErrErr) error { return nil }
}

func (this *TestMethod) ExprNtErrVoidFactory(_ struct{}) func(f.Req, f.Res, FunErrErr) {
	return func(_ f.Req, _ f.Res, _ FunErrErr) {}
}

func (this *TestMethod) ExprNtErrNoFactory(_ struct{}) func(f.Req, f.Res, FunErr) error {
	return func(_ f.Req, _ f.Res, _ FunErr) error { return nil }
}

func (this *TestMethod) ExprNtErrNoVoidFactory(_ struct{}) func(f.Req, f.Res, FunErr) {
	return func(_ f.Req, _ f.Res, _ FunErr) {}
}

func (this *TestMethod) HttpFuncFactory(_ struct{}) func(http.ResponseWriter, *http.Request) {
	return func(_ http.ResponseWriter, _ *http.Request) {}
}

func (this *TestMethod) FasthttpHandler(_ struct{}) fasthttp.RequestHandler {
	return func(_ *fasthttp.RequestCtx) {}
}

func (this *TestMethod) FasthttpFactory(_ struct{}) func(*fasthttp.RequestCtx) {
	return func(_ *fasthttp.RequestCtx) {}
}

func (this *TestMethod) FasthttpErrFactory(_ struct{}) func(*fasthttp.RequestCtx) error {
	return func(_ *fasthttp.RequestCtx) error { return nil }
}

func (this *TestMethod) SkipErr(_ error) {}

func (this *TestMethod) SkipMiddlewareHook() f.Handler {
	return func(_ f.Ctx) error { return nil }
}

func (this *TestMethod) SkipSliceFactory(_ []string) f.Handler {
	return func(_ f.Ctx) error { return nil }
}

func (this *TestMethod) SkipBoom(_ struct{}, _ *fasthttp.RequestCtx) error { return errBoom }

func (this *TestMethod) SkipNilCanonicalFactory(_ struct{}) f.Handler { return nil }

func (this *TestMethod) SkipNilFasthttpFactory(_ struct{}) func(*fasthttp.RequestCtx) { return nil }

var _ = Describe("ControllerMethod", func() {
	GetLogger().SetLogLevel(LevelDebug)
	t := reflect.TypeFor[*TestMethod]()
	ctrl := &TestMethod{}
	It("can check a method", func() {
		for method := range t.Methods() {
			if Strings(method.Name).HasPrefix("Skip") {
				continue
			}
			m, found := ControllerMethod{}.FromMethod(&method)
			Expect(found).To(BeTrue(), "Method not found: "+method.Name)
			Expect(m).NotTo(BeNil())
			name := method.Name
			defaults := []reflect.Value{}
			if p, ok := Strings(name).CutSuffix("Strict"); ok {
				name = p
			} else {
				defaults = append(defaults, reflect.ValueOf(struct{}{}))
			}
			name = CaseUtils(name).SnakeCase().String()
			Expect(Strings(name).ToUpper()).To(Equal(m.Name()))
			Expect(m.Handler(defaults, ctrl)).NotTo(BeNil())
		}
	})
	It("can propagate errors from annotated methods and return nil for nil factories", func() {
		s, ok := t.MethodByName("SkipBoom")
		Expect(ok).To(BeTrue())
		m, found := ControllerMethod{}.FromMethod(&s)
		Expect(found).To(BeTrue())
		h, ok := m.Handler([]reflect.Value{reflect.ValueOf(struct{}{})}, ctrl).(func(*fasthttp.RequestCtx) error)
		Expect(ok).To(BeTrue())
		Expect(h(&fasthttp.RequestCtx{})).To(MatchError(errBoom))

		nilCanonical, ok := t.MethodByName("SkipNilCanonicalFactory")
		Expect(ok).To(BeTrue())
		m, found = ControllerMethod{}.FromMethod(&nilCanonical)
		Expect(found).To(BeTrue())
		Expect(m.Handler([]reflect.Value{reflect.ValueOf(struct{}{})}, ctrl)).To(BeNil())

		nilFasthttp, ok := t.MethodByName("SkipNilFasthttpFactory")
		Expect(ok).To(BeTrue())
		m, found = ControllerMethod{}.FromMethod(&nilFasthttp)
		Expect(found).To(BeTrue())
		Expect(m.Handler([]reflect.Value{reflect.ValueOf(struct{}{})}, ctrl)).To(BeNil())
	})
	It("can report error on bad methods and ignores strict middleware hooks", func() {
		s, ok := t.MethodByName("SkipErr")
		Expect(ok).To(BeTrue())
		m, found := ControllerMethod{}.FromMethod(&s)
		Expect(found).To(BeFalse())
		Expect(m).To(BeNil())

		hook, ok := t.MethodByName("SkipMiddlewareHook")
		Expect(ok).To(BeTrue())
		m, found = ControllerMethod{}.FromMethod(&hook)
		Expect(found).To(BeFalse())
		Expect(m).To(BeNil())

		sliceFactory, ok := t.MethodByName("SkipSliceFactory")
		Expect(ok).To(BeTrue())
		m, found = ControllerMethod{}.FromMethod(&sliceFactory)
		Expect(found).To(BeFalse())
		Expect(m).To(BeNil())
	})
})
