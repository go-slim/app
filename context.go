package app

import (
	"context"
	"sync"
	"sync/atomic"

	"go-slim.dev/slim"
)

var closedchan chan struct{}

func init() {
	closedchan = make(chan struct{})
	close(closedchan)
}

// Lifecycle represents the lifecycle stages of a servlet
type Lifecycle int

const (
	// Unknown represents an undefined lifecycle stage
	Unknown Lifecycle = iota
	// Initialized indicates the servlet has been initialized
	Initialized
	// Started indicates the servlet has been started
	Started
	// Stopped indicates the servlet has been stopped
	Stopped
)

// RuntimeContext provides context for servlet runtime operations and lifecycle management.
// It gives servlets access to the application instance, allows them to track their current
// lifecycle stage, and provides the ability to watch other servlets' lifecycle events.
//
// RuntimeContext is provided to servlets during the Start() phase and allows servlets
// to express runtime dependencies using the Watchs() method.
type RuntimeContext struct {
	context.Context
	app    *App
	serv   Servlet
	mu     sync.RWMutex
	stage  Lifecycle
	events map[Lifecycle]map[string][]func() // Event subscriptions from other servlets
}

// Servlet returns the name of the servlet associated with this context.
// This is useful for logging and identifying the source of events.
func (c *RuntimeContext) Servlet() string {
	return c.serv.Name()
}

// Stage returns the current lifecycle stage of this servlet.
// This method is thread-safe and can be called from any goroutine.
// Typical usage is for debugging and monitoring servlet state.
func (c *RuntimeContext) Stage() Lifecycle {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.stage
}

// setState updates the servlet's lifecycle stage and notifies other servlets.
// This method is thread-safe and only allows forward progression through lifecycle stages.
// If the new stage is not more advanced than the current stage, the update is ignored.
func (c *RuntimeContext) setState(state Lifecycle) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if state <= c.stage {
		return
	}

	c.stage = state

	// Notify other servlets of the state change
	c.app.emit(state, c.Servlet())
}

// emit triggers registered callbacks for a specific lifecycle stage from a specific servlet.
// This method is called by the application when a servlet reaches a new lifecycle stage.
// It finds all callbacks registered for this stage/servlet combination, executes them,
// and then cleans up the registration to prevent memory leaks.
func (c *RuntimeContext) emit(stage Lifecycle, servlet string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if list, ok := c.events[stage][servlet]; ok {
		delete(c.events[stage], servlet)

		for _, f := range list {
			f()
		}
	}
}

// Watchs watches for completion of a specific lifecycle stage for the specified servlets.
// It returns a channel that is closed when ALL specified servlets reach the target stage.
// This method is the primary way for servlets to express runtime dependencies.
//
// # Dependencies
//
// Use this method to wait for other servlets to be ready before proceeding with
// operations that depend on them. This is more flexible than using Priority() for
// expressing dependencies because:
//
//   - It works at runtime, not just startup time
//   - It can wait for specific stages, not just initialization order
//   - It allows for complex dependency graphs
//   - It provides automatic handling of already-completed stages
//
// # Usage Examples
//
//	func (ws *WebService) Start(ctx *app.RuntimeContext) error {
//	    // Wait for database and cache to be started
//	    <-ctx.Watchs(app.Started, "database", "cache")
//
//	    // Now safe to use database and cache connections
//	    return ws.setupRoutes()
//	}
//
//	// Wait for multiple stages
//	<-ctx.Watchs(app.Initialized, "config-service")
//	<-ctx.Watchs(app.Started, "database", "cache", "message-queue")
//
// # Behavior
//
//   - If a servlet has already reached the target stage, the channel is closed immediately
//   - If the servlet name doesn't exist, the channel will never close (handle with care)
//   - The channel is closed when ALL specified servlets reach the target stage
//   - Empty servlets list returns a closed channel immediately
//   - The method is thread-safe and can be called from any goroutine
//
// Parameters:
//   - stage: The lifecycle stage to watch for (Initialized, Started, Stopped)
//   - servlets: Names of servlets to watch (must be unique names from other servlets)
//
// Returns:
//   - <-chan struct{}: A read-only channel that closes when all conditions are met
//
// Warning: Make sure servlet names are correct, as typos will result in channels
// that never close, causing deadlocks.
func (c *RuntimeContext) Watchs(stage Lifecycle, servlets ...string) <-chan struct{} {
	if len(servlets) == 0 {
		return closedchan
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.events[stage]; !ok {
		c.events[stage] = make(map[string][]func())
	}

	// Use unbuffered channel and close it to notify completion
	done := make(chan struct{})

	var waits atomic.Int32
	for _, servlet := range servlets {
		waits.Add(1)
		c.events[stage][servlet] = append(c.events[stage][servlet], func() {
			if waits.Add(-1) == 0 {
				close(done)
			}
		})
	}

	// Check for already completed stages to ensure immediate triggering
	go c.app.seek(stage, c.serv.Name())

	return done
}

// InitialContext provides context during servlet initialization phase.
// It allows servlets to register middleware and routes that will be applied
// when the application starts. This context is provided to the Init() method
// of each servlet.
//
// # Initialization Phase
//
// During initialization, servlets should:
//   - Register global middleware using Use()
//   - Register route controllers using Routes() or Hosts()
//   - Set up initial configuration
//   - Prepare resources that don't depend on other servlets
//
// # Route Organization
//
// Routes are organized into groups:
//   - Routes(): Regular routes that apply to the main domain
//   - Hosts(): Host-specific routes for multi-domain applications
//
// All routes registered through the same InitialContext will share the
// same middleware stack registered via Use().
type InitialContext struct {
	*RuntimeContext
	serv *simpleServlet
}

// Use registers middleware that will be applied to all routes registered by this servlet.
// Middleware is executed in the order they are registered, with the first middleware
// being executed first in the chain.
//
// Common middleware includes:
//   - Logging and request tracking
//   - Authentication and authorization
//   - Rate limiting
//   - CORS handling
//   - Request/response compression
//
// Example:
//
//	func (ds *DatabaseServlet) Init(ctx *app.InitialContext) error {
//	    ctx.Use(
//	        loggingMiddleware,
//	        authMiddleware,
//	        databaseTransactionMiddleware,
//	    )
//
//	    ctx.Routes(&UserController{})
//	    return nil
//	}
func (c *InitialContext) Use(middleware ...slim.MiddlewareFunc) {
	c.serv.middleware = append(c.serv.middleware, middleware...)
}

// Routes registers controllers with the servlet for the main domain.
// All routes registered through this method will share the same middleware stack
// registered via Use(). Routes are applied in the order they're registered.
//
// This is the most common way to register routes for single-domain applications
// or the main routes in multi-domain applications.
//
// Example:
//
//	ctx.Routes(
//	    &UserController{},
//	    &ProductController{},
//	    &AdminController{},
//	)
//
//	// Register a simple function controller
//	ctx.Routes(&app.ControllerFunc(func(r slim.RouteCollector) {
//	    r.Get("/health", healthCheck)
//	}))
func (c *InitialContext) Routes(controllers ...Controller) {
	if len(controllers) > 0 {
		c.serv.routes = append(c.serv.routes, func(s *slim.Slim) {
			c.registerRoutes(s.Router(), controllers)
		})
	}
}

// Hosts registers host-specific routes for controllers on the specified host.
// This is useful for multi-domain applications or when you want to serve different
// content based on the hostname.
//
// Routes registered through different Hosts() calls will share the same
// middleware stack registered via Use(), but will only be served for requests
// matching the specified host.
//
// Example:
//
//	// API subdomain
//	ctx.Hosts("api.example.com", &APIController{})
//
//	// Admin subdomain
//	ctx.Hosts("admin.example.com", &AdminController{})
//
//	// Public website
//	ctx.Routes(&WebController{}) // Uses default host
func (c *InitialContext) Hosts(host string, controllers ...Controller) {
	if len(controllers) > 0 {
		c.serv.routes = append(c.serv.routes, func(s *slim.Slim) {
			router := s.RouterFor(host)
			if router == nil {
				router = s.Host(host)
			}
			c.registerRoutes(router, controllers)
		})
	}
}

// registerRoutes registers controllers with the provided router, applying middleware and route prefixes.
// This private helper method creates a route group that applies the servlet's middleware stack
// to all controllers, then handles route prefix logic for each controller.
func (c *InitialContext) registerRoutes(r slim.Router, controllers []Controller) {
	r.Group(func(r slim.RouteCollector) {
		// Apply servlet-level middleware to this route group
		r.Use(c.serv.middleware...)

		// Register each controller with optional route prefix
		for _, controller := range controllers {
			prefix := controller.RoutePrefix()
			if prefix != "" {
				r.Route(prefix, controller.InitRoutes)
			} else {
				controller.InitRoutes(r)
			}
		}
	})
}
