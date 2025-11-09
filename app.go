package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sort"
	"sync"

	"go-slim.dev/env"
	"go-slim.dev/l4g"
	"go-slim.dev/slim"
)

// App represents a web application instance with servlet lifecycle management.
// It provides a modular architecture where servlets can be registered, started, and stopped
// in a controlled manner with dependency management and graceful shutdown.
type App struct {
	mu       sync.RWMutex       // Protects concurrent access to app state
	ctx      context.Context    // Application context for cancellation and propagation
	cancel   context.CancelFunc // Function to cancel the application context
	config   *Config            // Application configuration
	servlets servlets           // Registered servlets sorted by priority
	kernel   *slim.Slim         // HTTP router and middleware handler
	started  chan struct{}      // Signal channel indicating app has started
	exit     chan chan error    // Channel for shutdown coordination
	shutdown chan struct{}      // Channel to signal shutdown completion
	logger   *l4g.Logger        // Application logger
}

// New creates a new application instance with the provided configuration.
// It initializes the internal state, sets up default context and logger if not provided,
// and prepares the application for servlet registration and startup.
//
// Parameters:
//   - config: Application configuration containing server, routing, and logging settings
//
// Returns:
//   - *App: A new application instance ready for servlet registration
func New(config Config) *App {
	// Create a cancelable context for shutdown coordination
	baseCtx := config.Context
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	ctx, cancel := context.WithCancel(baseCtx)

	app := &App{
		ctx:      ctx,
		cancel:   cancel,
		config:   &config,
		started:  make(chan struct{}),
		exit:     make(chan chan error),
		shutdown: make(chan struct{}),
		logger:   config.Logger,
	}
	if app.logger == nil {
		app.logger = l4g.Default()
	}
	return app
}

// Use registers one or more servlets with the application.
// Servlets are wrapped in a simpleServlet wrapper that provides lifecycle management
// and event handling capabilities. The registration validates that servlet names are unique
// and sorts servlets by priority for proper startup ordering.
//
// This method must be called before Start(). After the application has started,
// calling Use() will return ErrAppAlreadyStarted.
//
// Parameters:
//   - ss: One or more servlets to register with the application
//
// Returns:
//   - error: ErrServletAlreadyRegistered if a servlet with the same name exists,
//     ErrAppAlreadyStarted if the application has already started
//
// Example:
//
//	app := app.New(config)
//	app.Use(&DatabaseServlet{}, &CacheServlet{}, &WebServlet{})
//	err := app.Start()
func (s *App) Use(ss ...Servlet) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	select {
	case <-s.started:
		return ErrAppAlreadyStarted
	default:
	}
	if len(ss) == 0 {
		return nil
	}
	resolves := make(servlets, 0, len(ss))
	for _, servlet := range ss {
		for _, used := range s.servlets {
			if used.Name() == servlet.Name() {
				return fmt.Errorf(`%w for "%q"`, ErrServletAlreadyRegistered, servlet.Name())
			}
		}
		serv := &simpleServlet{
			Servlet: servlet,
		}
		serv.ctx = &RuntimeContext{
			Context: s.ctx,
			app:     s,
			serv:    servlet,
			events:  make(map[Lifecycle]map[string][]func()),
		}
		resolves = append(resolves, serv)
	}
	s.servlets = append(s.servlets, resolves...)
	return nil
}

// Start initializes and starts the application in the correct sequence.
// The startup process follows these phases:
//  1. Sort servlets by priority (lower numbers start first)
//  2. Initialize all servlets (calls servlet.Init())
//  3. Configure the HTTP kernel with routing settings
//  4. Register all routes from all servlets
//  5. Start all servlets (calls servlet.Start())
//  6. Start the HTTP server
//
// If any phase fails, the startup process stops and returns the error.
// This method can only be called once per application instance.
//
// Returns:
//   - error: ErrAppAlreadyStarted if Start() was already called,
//     or any error from the servlet initialization/startup process
//
// Example:
//
//	app := app.New(config)
//	app.Use(&DatabaseServlet{}, &WebServlet{})
//	if err := app.Start(); err != nil {
//	    log.Fatal("Failed to start application:", err)
//	}
func (s *App) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	select {
	case <-s.started:
		return ErrAppAlreadyStarted
	default:
		close(s.started)
	}
	var err error
	call := func(fn func() error) {
		if err == nil {
			err = fn()
		}
	}
	call(s.sortServlets)    // Sort servlets by priority
	call(s.initServlets)    // Initialize all servlets
	call(s.configureKernel) // Configure application kernel
	call(s.configureRoutes) // Register all routes
	call(s.bootServlets)    // Start all servlets
	call(s.bootstrap)       // Start the web server
	return err
}

// sortServlets sorts all registered servlets by priority in ascending order.
// Lower priority numbers start first. This ensures deterministic startup order.
func (s *App) sortServlets() error {
	sort.Sort(s.servlets)
	return nil
}

// initServlets initializes all registered servlets by calling their Init method.
// This is the first phase of application startup. If any servlet fails to initialize,
// the entire startup process is aborted.
func (s *App) initServlets() error {
	for _, servlet := range s.servlets {
		if err := servlet.init(); err != nil {
			return err
		}
	}
	return nil
}

// configureKernel creates and configures the HTTP router/kernel.
// Sets up the slim framework instance with debug mode and applies any custom kernel configuration.
func (s *App) configureKernel() error {
	kernel := slim.New()
	kernel.Debug = s.config.Debug
	kernel.HideBanner = s.config.HideBanner
	s.config.touchKernel(kernel)
	s.kernel = kernel
	return nil
}

func (s *App) configureRoutes() error {
	// Register routes in servlet order
	for _, serv := range s.servlets {
		for _, route := range serv.routes {
			route(s.kernel)
		}
	}
	return nil
}

func (s *App) bootServlets() error {
	for _, servlet := range s.servlets {
		if err := servlet.start(); err != nil {
			return err
		}
	}
	return nil
}

func (s *App) bootstrap() error {
	go s.startWebServer()
	go s.listenExit()
	return nil
}

// startWebServer starts the HTTP server with proper configuration
func (s *App) startWebServer() {
	addr := s.config.Server.Addr
	if addr == nil {
		host := env.String("SERVER_ADDR")
		port := env.Int("SERVER_PORT")

		var err error
		addr, err = net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:%d", host, port))
		if err != nil {
			s.logger.Fatal("invalid web server address", l4g.Err(err))
		}
	}

	config := s.config.Server
	srv := &http.Server{
		Addr:           addr.String(),
		Handler:        s.kernel,
		MaxHeaderBytes: config.MaxHeaderBytes,
		ReadTimeout:    config.ReadTimeout,
		WriteTimeout:   config.WriteTimeout,
		IdleTimeout:    config.IdleTimeout,
		TLSConfig:      config.TLSConfig,
	}

	if srv.MaxHeaderBytes <= 0 {
		srv.MaxHeaderBytes = env.Int("SERVER_MAX_HEADER_BYTES", http.DefaultMaxHeaderBytes)
	}
	if srv.WriteTimeout <= 0 {
		srv.WriteTimeout = env.Duration("SERVER_WRITE_TIMEOUT")
	}
	if srv.ReadTimeout <= 0 {
		srv.ReadTimeout = env.Duration("SERVER_READ_TIMEOUT")
	}
	if srv.IdleTimeout <= 0 {
		srv.IdleTimeout = env.Duration("SERVER_IDLE_TIMEOUT")
	}

	srvErr := s.kernel.StartServer(srv)
	if srvErr != nil {
		s.logger.Fatal("encountered an error while serving listener", l4g.Err(srvErr))
	}
}

// listenExit handles graceful shutdown by stopping all servlets and closing the server
func (s *App) listenExit() {
	errChan := <-s.exit

	// Stop registered servlets in reverse order
	for i := len(s.servlets) - 1; i >= 0; i-- {
		servlet := s.servlets[i]
		if ex := servlet.stop(); ex != nil {
			s.logger.Error(
				"failed to stop servlet",
				l4g.String("servlet", servlet.Name()),
				l4g.Err(ex),
			)
		}
		s.emit(Stopped, servlet.Name())
	}

	// Close the HTTP server
	errChan <- s.kernel.Close()

	select {
	case <-s.shutdown:
	default:
		// Signal that shutdown is complete
		close(s.shutdown)
	}
}

// Stop gracefully shuts down the application.
// It stops all servlets in reverse priority order and closes the HTTP server.
// This method blocks until all servlets have been stopped and the server has been closed.
//
// If the application has not been started, this method returns nil immediately.
//
// Returns:
//   - error: Any error that occurred during the shutdown process
//
// Example:
//
//	app := app.New(config)
//	app.Use(&DatabaseServlet{}, &WebServlet{})
//	app.Start()
//
//	// ... application runs ...
//
//	if err := app.Stop(); err != nil {
//	    log.Printf("Error during shutdown: %v", err)
//	}
func (s *App) Stop() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	select {
	case <-s.started:
		// Cancel the context to signal shutdown to any waiting functions
		s.cancel()
		exit := make(chan error)
		s.exit <- exit
		return <-exit
	default:
		// Cancel the context even if not started, in case Run() is waiting
		s.cancel()
		return nil
	}
}

// emit triggers lifecycle events for all servlets except the source servlet
// servlet parameter represents the servlet that triggered this event
func (a *App) emit(stage Lifecycle, servlet string) {
	for _, serv := range a.servlets {
		// Skip the source servlet that triggered this event
		if serv.ctx.Servlet() != servlet {
			serv.ctx.emit(stage, servlet)
		}
	}
}

func (a *App) seek(stage Lifecycle, servlet string) {
	var src *simpleServlet
	var resolves []string
	for _, serv := range a.servlets {
		touch := serv.ctx.Servlet()
		if touch == servlet {
			src = serv
			continue
		}
		// Trigger events for servlets that have already reached or passed the target stage
		// Skip the source servlet that triggered this event
		if serv.ctx.Stage() >= stage {
			resolves = append(resolves, touch)
		}
	}
	if src == nil || len(resolves) == 0 {
		return
	}
	for _, resolve := range resolves {
		src.ctx.emit(stage, resolve)
	}
}
