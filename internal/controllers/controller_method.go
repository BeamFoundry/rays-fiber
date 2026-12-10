package controllers

import (
	"net/http"
	"reflect"

	. "github.com/BeamFoundry/rays/pkg/lang"
	"github.com/valyala/fasthttp"

	"github.com/gofiber/fiber/v3"
)

type fiberMethodFunc struct {
	CANONICAL           fiber.Handler
	CANONICAL_VOID      func(fiber.Ctx)
	EXPR                func(fiber.Req, fiber.Res) error
	EXPR_VOID           func(fiber.Req, fiber.Res)
	EXPR_NT             func(fiber.Req, fiber.Res, func() error) error
	EXPR_NT_VOID        func(fiber.Req, fiber.Res, func() error)
	EXPR_NT_NO          func(fiber.Req, fiber.Res, func()) error
	EXPR_NT_NO_VOID     func(fiber.Req, fiber.Res, func())
	EXPR_NT_ERR         func(fiber.Req, fiber.Res, func(error) error) error
	EXPR_NT_ERR_VOID    func(fiber.Req, fiber.Res, func(error) error)
	EXPR_NT_ERR_NO      func(fiber.Req, fiber.Res, func(error)) error
	EXPR_NT_ERR_NO_VOID func(fiber.Req, fiber.Res, func(error))
	HTTP_HANDLER_FUNC   func() http.HandlerFunc
	HTTP_HANDLER        func() http.Handler
	HTTP_FUNC           func(http.ResponseWriter, *http.Request)
	FASTHTTP            func(*fasthttp.RequestCtx)
	FASTHTTP_ERR        func(*fasthttp.RequestCtx) error
}

type fiberFactoryMethodFunc struct {
	CANONICAL_FACTORY           func() fiber.Handler
	CANONICAL_VOID_FACTORY      func() func(fiber.Ctx)
	EXPR_FACTORY                func() func(fiber.Req, fiber.Res) error
	EXPR_VOID_FACTORY           func() func(fiber.Req, fiber.Res)
	EXPR_NT_FACTORY             func() func(fiber.Req, fiber.Res, func() error) error
	EXPR_NT_VOID_FACTORY        func() func(fiber.Req, fiber.Res, func() error)
	EXPR_NT_NO_FACTORY          func() func(fiber.Req, fiber.Res, func()) error
	EXPR_NT_NO_VOID_FACTORY     func() func(fiber.Req, fiber.Res, func())
	EXPR_NT_ERR_FACTORY         func() func(fiber.Req, fiber.Res, func(error) error) error
	EXPR_NT_ERR_VOID_FACTORY    func() func(fiber.Req, fiber.Res, func(error) error)
	EXPR_NT_ERR_NO_FACTORY      func() func(fiber.Req, fiber.Res, func(error)) error
	EXPR_NT_ERR_NO_VOID_FACTORY func() func(fiber.Req, fiber.Res, func(error))
	HTTP_FUNC_FACTORY           func() func(http.ResponseWriter, *http.Request)
	FASTHTTP_HANDLER            func() fasthttp.RequestHandler
	FASTHTTP_FACTORY            func() func(*fasthttp.RequestCtx)
	FASTHTTP_ERR_FACTORY        func() func(*fasthttp.RequestCtx) error
}

type ControllerMethods struct {
	CANONICAL,
	CANONICAL_VOID,
	EXPR,
	EXPR_VOID,
	EXPR_NT,
	EXPR_NT_VOID,
	EXPR_NT_NO,
	EXPR_NT_NO_VOID,
	EXPR_NT_ERR,
	EXPR_NT_ERR_VOID,
	EXPR_NT_ERR_NO,
	EXPR_NT_ERR_NO_VOID,
	HTTP_HANDLER_FUNC,
	HTTP_HANDLER,
	HTTP_FUNC,
	FASTHTTP,
	FASTHTTP_ERR,
	CANONICAL_FACTORY,
	CANONICAL_VOID_FACTORY,
	EXPR_FACTORY,
	EXPR_VOID_FACTORY,
	EXPR_NT_FACTORY,
	EXPR_NT_VOID_FACTORY,
	EXPR_NT_NO_FACTORY,
	EXPR_NT_NO_VOID_FACTORY,
	EXPR_NT_ERR_FACTORY,
	EXPR_NT_ERR_VOID_FACTORY,
	EXPR_NT_ERR_NO_FACTORY,
	EXPR_NT_ERR_NO_VOID_FACTORY,
	HTTP_FUNC_FACTORY,
	FASTHTTP_HANDLER,
	FASTHTTP_FACTORY,
	FASTHTTP_ERR_FACTORY Enum[ControllerMethods]
}

type ControllerMethod struct {
	method *reflect.Method
	Enum[ControllerMethods]
	hasAnnotation bool
}

func extractError(out []reflect.Value) error {
	if !out[0].IsNil() {
		ret, _ := out[0].Interface().(error)
		return ret
	}
	return nil
}

func (this *ControllerMethod) callFactory(defaults []reflect.Value, instance any) any {
	in := make([]reflect.Value, 0, 1+len(defaults))
	in = append(in, reflect.ValueOf(instance))
	in = append(in, defaults...)
	out := this.method.Func.Call(in)
	res := out[0].Interface()
	if isNilValue(res) {
		return nil
	}
	return res
}

func (this *ControllerMethod) Handler(defaults []reflect.Value, instance any) any {
	methods := Enum[ControllerMethods]{}.New()

	switch this.Enum {
	case methods.HTTP_HANDLER,
		methods.HTTP_HANDLER_FUNC,
		methods.CANONICAL_FACTORY,
		methods.CANONICAL_VOID_FACTORY,
		methods.EXPR_FACTORY,
		methods.EXPR_VOID_FACTORY,
		methods.EXPR_NT_FACTORY,
		methods.EXPR_NT_VOID_FACTORY,
		methods.EXPR_NT_NO_FACTORY,
		methods.EXPR_NT_NO_VOID_FACTORY,
		methods.EXPR_NT_ERR_FACTORY,
		methods.EXPR_NT_ERR_VOID_FACTORY,
		methods.EXPR_NT_ERR_NO_FACTORY,
		methods.EXPR_NT_ERR_NO_VOID_FACTORY,
		methods.HTTP_FUNC_FACTORY,
		methods.FASTHTTP_HANDLER,
		methods.FASTHTTP_ERR_FACTORY:
		return this.callFactory(defaults, instance)
	case methods.FASTHTTP_FACTORY:
		fn, ok := this.callFactory(defaults, instance).(func(*fasthttp.RequestCtx))
		if !ok {
			return nil
		}
		return fasthttp.RequestHandler(fn)
	}

	if !this.hasAnnotation {
		fn := reflect.ValueOf(instance).Method(this.method.Index).Interface()
		if this.Enum == methods.FASTHTTP {
			return fasthttp.RequestHandler(fn.(func(*fasthttp.RequestCtx)))
		}
		return fn
	}

	fn := this.method.Func
	recv := reflect.ValueOf(instance)
	var def reflect.Value
	if len(defaults) > 0 {
		def = defaults[0]
	}

	switch this.Enum {
	case methods.CANONICAL:
		return func(ctx fiber.Ctx) error {
			in := [3]reflect.Value{recv, def, reflect.ValueOf(&ctx).Elem()}
			return extractError(fn.Call(in[:]))
		}
	case methods.CANONICAL_VOID:
		return func(ctx fiber.Ctx) {
			in := [3]reflect.Value{recv, def, reflect.ValueOf(&ctx).Elem()}
			fn.Call(in[:])
		}
	case methods.EXPR:
		return func(req fiber.Req, res fiber.Res) error {
			in := [4]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem()}
			return extractError(fn.Call(in[:]))
		}
	case methods.EXPR_VOID:
		return func(req fiber.Req, res fiber.Res) {
			in := [4]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem()}
			fn.Call(in[:])
		}
	case methods.EXPR_NT:
		return func(req fiber.Req, res fiber.Res, next func() error) error {
			in := [5]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem(), reflect.ValueOf(next)}
			return extractError(fn.Call(in[:]))
		}
	case methods.EXPR_NT_VOID:
		return func(req fiber.Req, res fiber.Res, next func() error) {
			in := [5]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem(), reflect.ValueOf(next)}
			fn.Call(in[:])
		}
	case methods.EXPR_NT_NO:
		return func(req fiber.Req, res fiber.Res, next func()) error {
			in := [5]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem(), reflect.ValueOf(next)}
			return extractError(fn.Call(in[:]))
		}
	case methods.EXPR_NT_NO_VOID:
		return func(req fiber.Req, res fiber.Res, next func()) {
			in := [5]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem(), reflect.ValueOf(next)}
			fn.Call(in[:])
		}
	case methods.EXPR_NT_ERR:
		return func(req fiber.Req, res fiber.Res, next func(error) error) error {
			in := [5]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem(), reflect.ValueOf(next)}
			return extractError(fn.Call(in[:]))
		}
	case methods.EXPR_NT_ERR_VOID:
		return func(req fiber.Req, res fiber.Res, next func(error) error) {
			in := [5]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem(), reflect.ValueOf(next)}
			fn.Call(in[:])
		}
	case methods.EXPR_NT_ERR_NO:
		return func(req fiber.Req, res fiber.Res, next func(error)) error {
			in := [5]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem(), reflect.ValueOf(next)}
			return extractError(fn.Call(in[:]))
		}
	case methods.EXPR_NT_ERR_NO_VOID:
		return func(req fiber.Req, res fiber.Res, next func(error)) {
			in := [5]reflect.Value{recv, def, reflect.ValueOf(&req).Elem(), reflect.ValueOf(&res).Elem(), reflect.ValueOf(next)}
			fn.Call(in[:])
		}
	case methods.HTTP_FUNC:
		return func(w http.ResponseWriter, req *http.Request) {
			in := [4]reflect.Value{recv, def, reflect.ValueOf(&w).Elem(), reflect.ValueOf(req)}
			fn.Call(in[:])
		}
	case methods.FASTHTTP:
		return fasthttp.RequestHandler(func(ctx *fasthttp.RequestCtx) {
			in := [3]reflect.Value{recv, def, reflect.ValueOf(ctx)}
			fn.Call(in[:])
		})
	// case methods.FASTHTTP_ERR:
	default:
		return func(ctx *fasthttp.RequestCtx) error {
			in := [3]reflect.Value{recv, def, reflect.ValueOf(ctx)}
			return extractError(fn.Call(in[:]))
		}
	}
}

func (this *ControllerMethod) isAnonymousStruct(m reflect.Type) bool {
	if m.Name() != "" {
		return false
	}
	if m.Kind() == reflect.Pointer {
		m = m.Elem()
	}
	return m.Kind() == reflect.Struct && m.Name() == "" && m.PkgPath() == ""
}

func matchMethodSet(m, set reflect.Type, skip int) (string, bool) {
field:
	for field := range set.Fields() {
		f := field.Type
		if f.NumOut() != m.NumOut() {
			continue
		}
		if f.NumOut() > 1 || (f.NumOut() == 1 && f.Out(0) != m.Out(0)) {
			continue
		}
		if f.NumIn()+skip != m.NumIn() {
			continue
		}
		for j := range f.NumIn() {
			if f.In(j) != m.In(j+skip) {
				continue field
			}
		}
		return field.Name, true
	}
	return "", false
}

func (this ControllerMethod) FromMethod(method *reflect.Method) (*ControllerMethod, bool) {
	m := method.Type

	skip := 1
	//nolint:gocritic // Keeping it
	// GetLogging().Debug("Testing for anonymous method", "name", method.Name)
	if m.NumIn() > skip && this.isAnonymousStruct(m.In(skip)) {
		skip++
		this.hasAnnotation = true
	}
	this.method = method

	if name, ok := matchMethodSet(m, reflect.TypeFor[fiberMethodFunc](), skip); ok {
		if err := this.From(name); err == nil {
			return &this, true
		}
	}

	if this.hasAnnotation {
		if name, ok := matchMethodSet(m, reflect.TypeFor[fiberFactoryMethodFunc](), skip); ok {
			if err := this.From(name); err == nil {
				return &this, true
			}
		}
	}

	return nil, false
}

func (this *ControllerMethod) Method() *reflect.Method {
	return this.method
}
