package app

import (
	"go-slim.dev/slim"
)

var _ Controller = (*ControllerFunc)(nil)

// Servlet represents a pluggable service component in the application.
// Servlets are the core building blocks that encapsulate specific functionality
// and can be combined to create complex applications. Each servlet follows
// a well-defined lifecycle and can express dependencies on other servlets.
//
// # Lifecycle
//
//  1. Init: Called during application initialization. Use this phase to set up
//     resources, register middleware, and define routes.
//  2. Start: Called after all servlets are initialized. Use this phase to start
//     background services, establish connections, and wait for dependencies.
//  3. Stop: Called during application shutdown. Use this phase to clean up
//     resources, close connections, and perform graceful shutdown.
//
// # Example Implementation
//
//	type DatabaseServlet struct {}
//
//	func (ds *DatabaseServlet) Name() string { return "database" }
//	func (ds *DatabaseServlet) Priority() int { return 10 }
//
//	func (ds *DatabaseServlet) Init(ctx *app.InitialContext) error {
//	    // Register middleware and routes
//	    ctx.Use(databaseMiddleware)
//	    ctx.Routes(&app.ControllerFunc{
//	        func(r slim.RouteCollector) {
//	            r.Get("/health", ds.healthCheck)
//	        },
//	    })
//	    return nil
//	}
//
//	func (ds *DatabaseServlet) Start(ctx *app.RuntimeContext) error {
//	    // Connect to database
//	    return ds.connect()
//	}
//
//	func (ds *DatabaseServlet) Stop() error {
//	    // Close database connection
//	    return ds.close()
//	}
type Servlet interface {
	// Name returns the unique name of this servlet.
	// Names must be unique across all servlets in an application instance.
	// Use descriptive names like "database", "cache", "web-server", etc.
	Name() string

	// Priority returns the startup priority of this servlet.
	// Servlets with lower priority values are initialized and started first.
	// Use priority to express startup dependencies, but prefer using Watchs()
	// for runtime dependencies.
	//
	// Common priority ranges:
	//   0-9:   Infrastructure services (database, cache, message queue)
	//   10-19: Core services (authentication, configuration)
	//   20-29: Business logic services
	//   30+:   HTTP and API services
	Priority() int

	// Init initializes the servlet with the provided initial context.
	// This is called during application initialization before any servlets are started.
	// Use this phase to:
	//   - Register middleware using ctx.Use()
	//   - Register routes using ctx.Routes() or ctx.Hosts()
	//   - Set up initial state and configuration
	//   - Register event listeners if needed
	//
	// The InitialContext provides access to application configuration and allows
	// route registration. Resources that depend on other servlets should be
	// created in the Start() phase instead.
	Init(*InitialContext) error

	// Start starts the servlet with the runtime context.
	// This is called after all servlets have been initialized.
	// Use this phase to:
	//   - Start background services and goroutines
	//   - Establish network connections
	//   - Wait for dependencies using ctx.Watchs()
	//   - Perform health checks and readiness validation
	//
	// The RuntimeContext provides access to the application instance and allows
	// watching other servlets' lifecycle events for dependency management.
	Start(*RuntimeContext) error

	// Stop stops the servlet and performs cleanup.
	// This is called during application shutdown in reverse priority order.
	// Use this phase to:
	//   - Stop background services and goroutines
	//   - Close network connections and files
	//   - Release allocated resources
	//   - Flush pending data and perform graceful shutdown
	//
	// This method should complete quickly as the application will wait for
	// all servlets to stop before exiting.
	Stop() error
}

// Controller defines an interface for route controllers that can be registered
// with servlets. Controllers provide a way to organize routes into logical groups
// with optional prefixes and shared middleware.
//
// Controllers are typically used to group related functionality like API endpoints,
// web pages, or administrative interfaces.
//
// # Example Implementation
//
//	type UserController struct {
//	    userService *UserService
//	}
//
//	func (uc *UserController) RoutePrefix() string {
//	    return "/users"
//	}
//
//	func (uc *UserController) InitRoutes(r slim.RouteCollector) {
//	    r.Get("", uc.listUsers)
//	    r.Post("", uc.createUser)
//	    r.Get("/:id", uc.getUser)
//	    r.Put("/:id", uc.updateUser)
//	    r.Delete("/:id", uc.deleteUser)
//	}
type Controller interface {
	// RoutePrefix returns the route prefix for this controller.
	// If empty string is returned, routes are registered at the root level.
	// The prefix should not include leading or trailing slashes.
	//
	// Examples:
	//   ""    -> routes at / (root level)
	//   "api" -> routes at /api
	//   "users" -> routes at /users
	RoutePrefix() string

	// InitRoutes initializes routes for this controller using the provided route collector.
	// This method is called during servlet initialization and should register all
	// routes handled by this controller.
	//
	// Use r.Get(), r.Post(), r.Put(), r.Delete(), etc. to register routes.
	// Use r.Use() to register controller-level middleware that applies to all
	// routes in this controller.
	//
	// Example:
	//   func (uc *UserController) InitRoutes(r slim.RouteCollector) {
	//       r.Use(authMiddleware) // Apply to all routes in this controller
	//       r.Get("", uc.list)
	//       r.Get("/:id", uc.get)
	//       r.Post("", uc.create)
	//   }
	InitRoutes(r slim.RouteCollector)
}

// ControllerFunc is an adapter that allows functions to be used as controllers.
// This is useful for simple controllers that don't need to maintain state.
//
// # Example
//
//	ctrl := app.ControllerFunc(func(r slim.RouteCollector) {
//	    r.Get("/health", func(c slim.Context) error {
//	        return c.JSON(200, map[string]string{"status": "ok"})
//	    })
//	})
//
//	ctx.Routes(ctrl)
type ControllerFunc func(r slim.RouteCollector)

func (f ControllerFunc) RoutePrefix() string              { return "" }
func (f ControllerFunc) InitRoutes(r slim.RouteCollector) { f(r) }

// servlets is a slice of simpleServlet that implements sort.Interface for sorting by priority
type servlets []*simpleServlet

// Len returns the number of servlets in the slice
func (s servlets) Len() int { return len(s) }

// Less reports whether the servlet at index i should sort before the servlet at index j
// Servlets with lower priority values come first
func (s servlets) Less(i, j int) bool { return s[i].Priority() < s[j].Priority() }

// Swap swaps the servlets at indices i and j
func (s servlets) Swap(i, j int) { s[i], s[j] = s[j], s[i] }

// simpleServlet wraps a Servlet to provide lifecycle management and additional capabilities
type simpleServlet struct {
	Servlet
	ctx        *RuntimeContext       // Runtime context for lifecycle and event management
	middleware []slim.MiddlewareFunc // Servlet-level middleware stack
	routes     []func(*slim.Slim)    // Route registration functions
}

// init initializes the servlet and sets its state to Initialized
func (s *simpleServlet) init() error {
	defer s.ctx.setState(Initialized)
	ctx := InitialContext{s.ctx, s}
	err := s.Init(&ctx)
	return err
}

// start starts the servlet and sets its state to Started
func (s *simpleServlet) start() error {
	defer s.ctx.setState(Started)
	return s.Servlet.Start(s.ctx)
}

// stop stops the servlet and sets its state to Stopped
func (s *simpleServlet) stop() error {
	defer s.ctx.setState(Stopped)
	return s.Servlet.Stop()
}
