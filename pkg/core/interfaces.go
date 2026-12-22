package core

import (
	"reflect"

	"github.com/gofiber/fiber/v3"

	. "github.com/BeamFoundry/rays/pkg/core"
	. "github.com/BeamFoundry/rays/pkg/lang"
)

// FiberServer is a [core.Server] [core.BeamAttribute] scoped to Rays Fiber servers.
//
// When embedded on a Beam (untagged or with a `Name:"<server>"` struct tag), it registers:
//   - the "FiberServer" attribute with value "<server>" (defaulting to "primary"), used by Rays Fiber
//     components to group server-specific configuration, listeners, and filters; and
//   - the parent "Server" attribute with value "rays.fiber.<server>", allowing framework-agnostic
//     modules such as rays-web-security to isolate Fiber servers from other web frameworks.
//
// Example:
//
//	type ApiController struct {
//	  FiberController
//	  FiberServer    `Name:"api"`
//	  RequestMapping `Path:"/api"`
//	}
type FiberServer interface {
	Server
	_FiberServer()
}

// FiberController is a Stereotype marker interface representing a Controller type.
//
// It's an equivalent to a fiber Group as it reference a URL via a RequestMapping marker interface,
// it hosts a list of middleware embedded directly on its type and define handlers with its methods.
//
// As with other Stereotype, it supports dependency injection and post-construct initialization.
// Also it must be registered with a type assertion to be discovered.
//
// As with its [FiberPathFilter] counterpart it can hosts middlewares, [FiberHandler] embedded,
// to be configured using methods implementing interface on it.
//
// On methods defining endpoint the RequestMapping must be indicated in an anonymous struct, as its
// first argument. That struct can contain other middleware [FiberHandler] and injection.
//
// All [Fiber handlers] type are supported but the function arguments must be on the [FiberController]
// method argument, not on a returned function. See example below.
//
// NOTE: As most component linked to [fiber], it supports the [FiberServer] annotation to register
// [FiberController] on a different server than the one defined in "primary" configuration.
//
// Example:
//
//	type UserController struct {
//	  FiberPathFilter
//	  RequestMapping `Path:"/user"`
//	  Logger // using the Logger middleware
//	  userRepository UserRepository `@:"Inject"`
//	}
//
//	// LoggerConfig implements [middleware.LoggerConfig]
//	func (this *UserController) LoggerConfig(config *logger.Config) {
//	  // changing the default logging configuration
//	}
//
//	// UserDetails endpoint let change the user informations
//	//
//	// Endpoint will be on "/user/details" path and the method is "POST"
//	func (this *UserController) UserDetails(
//	  _ struct{
//	    RequestMapping `Path:"/details" Method:"POST"`
//	  },
//	  ctx fiber.Ctx,
//	) error {
//	  // Save user details
//	}
//
// [Fiber handlers]: https://docs.gofiber.io/guide/routing#handler-types
type FiberController interface {
	Controller
	_FiberController()
}

// FiberPathFilter is a Stereotype marker interface representing a specialized Component type.
//
// Its role is to define a list of middleware to apply to a path prefix.
//
// As with its [FiberController] counterpart it can hosts middlewares, [FiberHandler] embedded,
// to be configured using methods implementing interface on it.
//
// NOTE: As most component linked to [fiber], it supports the [FiberServer] annotation to register
// [FiberPathFilter] on a different server than the one defined in "primary" configuration.
//
// NOTE: If no RequestMapping is used the middlewares will be registered for all [FiberController], like done by [fiber.App.Use],
// with no path as first argument.
//
// NOTE: If a RequestMapping is used on it with only a "Path" struct tag, it will act as with [fiber.App.Use] with a path prefix.
//
// WARNING: If a RequestMapping is used with both "Path" and "Method" struct tags, the path argument will NOT be interpreted as
// a path prefix like with [fiber.App.Use] but as a [Fiber endpoint path] and should contain a wildcard if not used for a
// specific endpoint.
//
// Example:
//
//	type AppPathFilter struct {
//	  FiberPathFilter
//	  RequestMapping `Path:"/api"`
//	  Logger
//	}
//
//	//  LoggerConfig implements [middleware.LoggerConfig]
//	func (this *AppPathFilter) LoggerConfig(config *logger.Config) {
//	  // changing the default logging configuration
//	}
//
// [Fiber endpoint path]: https://docs.gofiber.io/guide/routing#paths
type FiberPathFilter interface {
	Component
	_FiberPathFilter()
}

// FiberAppProvider is an interface to an internal object, used to define, customize, start and shutdown [fiber.App] objects.
// It is mostly made accessible to access the [fiber.App] in testing.
//
// NOTE: As with all objects it has to be injected, or a reference be obtained in testing with GetScopedBeamInstance.
//
// Example:
//
//	appProvider := GetBeamScopedInstance[FiberAppProvider]()
//	app, err := appProvider.Provide(reflect.TypeFor[*MyController]())
type FiberAppProvider interface {
	// Provide() will return the [fiber.App] instance associated with the given controller type.
	//
	// The parameter must be the [reflect.Type] of a [FiberController] marked struct pointer
	// (for example, reflect.TypeFor[*MyController]()). If the controller type embeds a [FiberServer]
	// annotation, Provide() resolves the [fiber.App] configured for that server name;
	// otherwise it returns the default "primary" [fiber.App]. Bare [core.Server] annotations are
	// rejected with LegacyServerAttribute. If the annotated server name is not configured,
	// Provide() returns a nil app and an InvalidServerName [Error].
	Provide(controllerType reflect.Type) (*fiber.App, Error)

	// Shutdown() will end all instances.
	Shutdown() Error
}

// FiberConfig is an interface a [Component] must implements to have an object that can change the default [fiber.Config].
//
// NOTE: As most component linked to [fiber], it supports the [FiberServer] annotation to register
// [FiberConfig] on a different server than the one defined in "primary" configuration.
type FiberConfig interface {
	FiberConfig(*fiber.Config)
}

// FiberErrorHandler is an optional interface that a [FiberController] may implement
// to provide a custom [fiber.ErrorHandler] scoped to the routes registered by that controller.
//
// When an error is returned while handling a request routed to a controller implementing
// FiberErrorHandler, its ErrorHandler() takes precedence over any global ErrorHandler
// configured via [FiberConfig] and over [fiber.DefaultErrorHandler].
//
// If ErrorHandler() returns nil, or for routes belonging to controllers that do not
// implement FiberErrorHandler (or unmatched routes), error handling falls back to the
// [FiberConfig] ErrorHandler if defined, or to [fiber.DefaultErrorHandler].
//
// Example:
//
//	type ApiController struct {
//	  FiberController
//	  RequestMapping `Path:"/api"`
//	}
//
//	// ErrorHandler implements [core.FiberErrorHandler].
//	func (this *ApiController) ErrorHandler() fiber.ErrorHandler {
//	  return func(ctx fiber.Ctx, err error) error {
//	    return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
//	  }
//	}
type FiberErrorHandler interface {
	// ErrorHandler returns the [fiber.ErrorHandler] function used to process errors
	// produced by this controller's routes.
	ErrorHandler() fiber.ErrorHandler
}

// FiberListenConfig is an interface a [Component] must implements to have an object that can change the default [fiber.ListenConfig].
//
// NOTE: As most component linked to [fiber], it supports the [FiberServer] annotation to register
// [FiberListenConfig] on a different server than the one defined in "primary" configuration.
type FiberListenConfig interface {
	FiberListenConfig(*fiber.ListenConfig)
}

// FiberHandler is the interface a middleware must implements to be embedded in a [FiberController] or [FiberPathFilter].
//
// NOTE: Fiber middlewares have been adapted in custom structs already. Please see the middleware package.
type FiberHandler interface {
	Handler() fiber.Handler
}

// FiberPreTxHandler is an optional marker interface that a [FiberHandler]
// (such as OpenTelemetry tracing middleware) may implement to indicate that its
// handler enriches the request context and must run before transaction context
// binding.
type FiberPreTxHandler interface {
	FiberHandler
	PreTxBinding()
}

// FiberFilterHandler is the interface describing a middleware that register around a fiber.Handler.
//
// NOTE: The Timeout middleware is only [FiberFilterHandler] provided.
//
// WARNING: FiberFilterHandler can only be used in [FiberController].
type FiberFilterHandler interface {
	Filter(fiber.Handler) fiber.Handler
}

// StorageEngine is the interface a [fiber.Storage] adapter should implement to be registered inside a [StorageProvider].
//
// NOTE: The name of the [StorageEngine] driver is taken from its Qualifier.
type StorageEngine interface {
	Storage(instance string) fiber.Storage
}

// StorageProvider is the interface of an internal [Service] that detects [StorageEngine] and can provide them to middlewares.
//
// Each storage drivers register a default instance (named "primary") associated to its name. Middleware configuration
// should include a string field indicating the storage driver name and optionally followed by a colon ":" and an
// instance name. For example : "memory:primary".
//
// Using this syntax and an injected [StorageProvider] should be enough for a middleware requiring a fiber.Storage to
// be configured.
type StorageProvider interface {
	Provide(name string) fiber.Storage
}
