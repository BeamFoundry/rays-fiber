package controllers

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/lang"
	. "github.com/BeamFoundry/rays/pkg/web"

	. "github.com/BeamFoundry/rays-fiber/internal/security"
	. "github.com/BeamFoundry/rays-fiber/pkg/core"

	. "github.com/BeamFoundry/rays-web-security/pkg/config"
	. "github.com/BeamFoundry/rays-web-security/pkg/core"
)

const defaultShutdownTimeout = 10 * time.Second

type DefaultFiberAppProvider struct {
	Application
	appsConfig          *FiberAppServerConfig        `@:"Inject"`
	filters             map[string][]FiberPathFilter `@:"Inject{GroupBy=FiberServer,Default=primary}"`
	logger              Logging                      `@:"Inject"`
	fiberHttpSecurity   map[string][]*HttpSecurity   `@:"Inject{GroupBy=FiberServer}"`
	apps                map[string]*fiber.App
	globalTxBound       map[string]bool
	shutdownTimeouts    map[string]time.Duration
	securityMiddlewares Foundry[*FiberSecurityAppHandler] `@:"Inject"`
	securityFilterChain Optional[SecurityFilterChain]     `@:"Inject"`
	txManager           Optional[TransactionManager]      `@:"Inject"`
	lock                sync.Mutex
}

var _, _ = any(&DefaultFiberAppProvider{}).(Stereotype)

var _ FiberAppProvider = &DefaultFiberAppProvider{}

// HasApp reports whether a Fiber app has been initialized for the given server name.
func (this *DefaultFiberAppProvider) HasApp(name string) bool {
	this.lock.Lock()
	defer this.lock.Unlock()
	_, ok := this.apps[name]
	return ok
}

func (this *DefaultFiberAppProvider) hasGlobalTxBinding(controllerType reflect.Type) bool {
	server := defaultServerName
	if controllerType != nil {
		if vals, err := DefaultTypeCache.ParseForInterface[FiberServer](controllerType); err == nil {
			if name := vals.GetOrDefault("Name", ""); name != "" {
				server = name
			}
		}
	}
	this.lock.Lock()
	defer this.lock.Unlock()
	return this.globalTxBound[server]
}

func (this *DefaultFiberAppProvider) provide(name string) (*fiber.App, Error) {
	this.lock.Lock()
	defer this.lock.Unlock()
	if app, ok := this.apps[name]; ok {
		return app, nil
	}
	if !this.appsConfig.Exists(name) {
		return nil, NewError("InvalidServerName", fmt.Sprintf("Server configuration name %s not defined", name))
	}
	config := this.appsConfig.Config(name)
	app := fiber.New(config)
	txBound, err := this.customize(name, app)
	if err != nil {
		return nil, err
	}
	this.apps[name] = app
	if txBound {
		this.globalTxBound[name] = true
	}
	this.logger.Debug("AppProvider adding a new app", "name", name)
	return app, nil
}

// Provide implements [core.FiberAppProvider].
func (this *DefaultFiberAppProvider) Provide(controllerType reflect.Type) (*fiber.App, Error) {
	if err := validateNoLegacyServerAnnotation(controllerType, "FiberController"); err != nil {
		return nil, err
	}
	server := defaultServerName
	if controllerType != nil {
		vals, err := DefaultTypeCache.ParseForInterface[FiberServer](controllerType)
		if err != nil {
			return nil, err
		}
		if name := vals.GetOrDefault("Name", ""); name != "" {
			server = name
		}
	}
	return this.provide(server)
}

func (this *DefaultFiberAppProvider) customize(name string, app *fiber.App) (bool, Error) {
	securityServerName := FiberServerPrefix + "." + name
	chain, hasChain := this.securityFilterChain.Get()
	var hasSecurity bool
	if hasChain {
		var err Error
		hasSecurity, err = chain.HasHttpSecurity(securityServerName)
		if err != nil {
			return false, err
		}
	}
	if pathFilters, ok := this.filters[name]; ok {
		for _, pathFilter := range pathFilters {
			var path, method string
			mappingMethod := RequestMappingMethod{}.New().GET
			reflectType := reflect.TypeOf(pathFilter)
			if field := FindFieldWithAnnotation[RequestMapping](reflectType.Elem()); field != nil {
				if p, ok := field.Tag.Lookup("Path"); ok && p != "" {
					path = p
					if m, ok := field.Tag.Lookup("Method"); ok && m != "" {
						if err := mappingMethod.From(m); err != nil {
							this.logger.Error("IllegalArgumentException", fmt.Sprintf("Method %s is invalid", m))
							continue
						}
						method = mappingMethod.Name()
					}
				}
			}
			handlers := this.getInstanceHandlers(reflect.ValueOf(pathFilter))
			if hasSecurity {
				handlers = slices.DeleteFunc(handlers, func(handler FiberHandler) bool {
					var filter *reflect.StructField
					for field := range reflectType.Elem().Fields() {
						if field.Type == reflect.TypeOf(handler).Elem() {
							filter = FindFieldForInterface[SecurityEventFilter](field.Type)
						}
					}
					return filter != nil
				})
			}
			finalHandlers := []fiber.Handler{}
			for _, handler := range handlers {
				finalHandlers = append(finalHandlers, handler.Handler())
			}
			args := []any{}
			if method != "" {
				args = append(args, toAny(finalHandlers)...)
				switch mappingMethod {
				case RequestMappingMethod{}.New().ALL:
					app.All(path, args[0], args[1:]...)
				default:
					app.Add([]string{mappingMethod.String()}, path, args[0], args[1:]...)
				}
			} else {
				if path != "" {
					args = append(args, path)
				}
				args = append(args, toAny(finalHandlers)...)
				app.Use(args...)
			}
		}
	}

	txBound := false
	if hasSecurity {
		if txMgr, ok := this.txManager.Get(); ok {
			app.Use(bindTxContextHandler(txMgr))
			txBound = true
		}
		ctx := context.Background()
		ctx = context.WithValue(ctx, PrototypeContextProxyType, app)
		ctx = context.WithValue(ctx, PrototypeContextProxyInstance, name)
		mdw, err := this.securityMiddlewares.Forge(ctx)
		if err != nil {
			return false, err
		}
		this.logger.Debug("Initializing SecurityFilterChain", "server", securityServerName)
		if err := chain.Initialize(securityServerName, mdw); err != nil {
			return false, err
		}
		this.logger.Debug("SecurityFilterChain initialized", "server", securityServerName)
	}
	return txBound, nil
}

func bindTxContextHandler(txMgr TransactionManager) fiber.Handler {
	return func(c fiber.Ctx) error {
		prev := txMgr.GetContext()
		txMgr.SetContext(c.Context())
		defer txMgr.SetContext(prev)
		return c.Next()
	}
}

func (this *DefaultFiberAppProvider) getInstanceHandlers(instance reflect.Value) []FiberHandler {
	handlers := []FiberHandler{}
	value := instance
	annotedType := instance.Type()
	if annotedType.Kind() == reflect.Pointer {
		value = value.Elem()
		annotedType = annotedType.Elem()
	}
	for i := range annotedType.NumField() {
		field := annotedType.Field(i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			if middleware, ok := value.Field(i).Addr().Interface().(FiberHandler); ok {
				handlers = append(handlers, middleware)
			}
		}
	}
	return handlers
}

func (this *DefaultFiberAppProvider) snapshotShutdownState() (apps map[string]*fiber.App, timeouts map[string]time.Duration) {
	this.lock.Lock()
	defer this.lock.Unlock()
	return maps.Clone(this.apps), maps.Clone(this.shutdownTimeouts)
}

func (this *DefaultFiberAppProvider) Run(wg *sync.WaitGroup) {
	apps, _ := this.snapshotShutdownState()
	for name, app := range apps {
		address := this.appsConfig.Address(name)
		listener := this.appsConfig.Listener(name)
		this.lock.Lock()
		this.shutdownTimeouts[name] = listener.ShutdownTimeout
		this.lock.Unlock()
		wg.Go(func() {
			err := Try(func() {
				RaiseNilErr(app.Listen(address, listener))
			})
			err.LogError()
		})
	}
}

func shutdownContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout < 0 {
		return context.Background(), func() {}
	}
	if timeout == 0 {
		timeout = defaultShutdownTimeout
	}
	return context.WithTimeout(context.Background(), timeout)
}

func shutdownApp(name string, app *fiber.App, timeout time.Duration) Error {
	ctx, cancel := shutdownContext(timeout)
	defer cancel()

	var rawErr error
	err := Try(func() {
		rawErr = app.ShutdownWithContext(ctx)
	})
	if err != nil {
		if drainErr := app.Server().ShutdownWithContext(ctx); drainErr != nil {
			NewWrappedError("ShutdownError", drainErr, "server", name).LogError()
		}
		return err
	}
	if rawErr != nil && !errors.Is(rawErr, fiber.ErrNotRunning) {
		return NewWrappedError("ShutdownError", rawErr, "server", name)
	}
	return nil
}

// Shutdown stops all initialized Fiber apps, honoring each server's effective shutdownTimeout.
// Hook panics are contained per app; the panicking app's underlying server is still drained
// directly with the effective timeout (bypassing hooks), remaining servers still shut down, and
// real drain errors (excluding [fiber.ErrNotRunning]) are wrapped with ShutdownError so callers
// can inspect them with errors.Is. Note that when a bounded shutdown times out while a request is
// still in flight, fasthttp resets its internal stop flag on return, so an existing keep-alive
// connection may admit another request if the process outlives Shutdown.
func (this *DefaultFiberAppProvider) Shutdown() Error {
	var firstErr Error
	apps, timeouts := this.snapshotShutdownState()
	for name, app := range apps {
		timeout, ok := timeouts[name]
		if !ok {
			timeout = this.appsConfig.ShutdownTimeout(name)
		}
		if err := shutdownApp(name, app, timeout); err != nil {
			if firstErr == nil {
				firstErr = err
			} else {
				err.LogError()
			}
		}
	}
	return firstErr
}

func (this *DefaultFiberAppProvider) PostConstruct() Error {
	this.apps = map[string]*fiber.App{}
	this.globalTxBound = map[string]bool{}
	this.shutdownTimeouts = map[string]time.Duration{}
	for _, pathFilter := range this.filters[defaultServerName] {
		if err := validateNoLegacyServerAnnotation(reflect.TypeOf(pathFilter), "FiberPathFilter"); err != nil {
			return err
		}
	}
	for name := range this.appsConfig.config.servers {
		if HasMappedPathFilter(this.filters[name]) || len(this.fiberHttpSecurity[name]) > 0 {
			if _, err := this.provide(name); err != nil {
				return err
			}
		}
	}
	return nil
}
