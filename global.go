package app

import (
	"os"
	"os/signal"
	"syscall"

	"go-slim.dev/l4g"
)

var app *App

func init() {
	app = New(Config{})
}

// Init initializes the global application instance with the provided configuration.
// This function should be called before any other global functions in this package.
// It updates the configuration, context, and logger of the global app instance.
//
// This is the global convenience API - for better testability and multiple instances,
// consider using app.New() and working with the instance directly.
//
// Parameters:
//   - config: Application configuration that will replace the default configuration
//
// Example:
//
//	config := app.Config{
//	    Debug: true,
//	    Server: app.ServerConfig{...},
//	}
//	app.Init(config)
//	app.Use(&DatabaseServlet{}, &WebServlet{})
func Init(config Config) {
	app.config = &config
	if config.Context != nil {
		app.ctx = config.Context
	}
	if config.Logger != nil {
		app.logger = config.Logger
	}
}

// Use registers servlets with the global application instance
// Call Init() before using this function to ensure proper configuration
func Use(servlets ...Servlet) error {
	return app.Use(servlets...)
}

// Start starts the global application instance
// Call Init() before using this function to ensure proper configuration
func Start() error {
	return app.Start()
}

// Stop stops the global application instance gracefully
func Stop() error {
	return app.Stop()
}

// Run starts the application and waits for termination signals
// Call Init() before using this function to ensure proper configuration
func Run() error {
	if err := Start(); err != nil {
		return err
	}

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT)

	// Wait for either OS signal or shutdown completion
	select {
	case sig := <-ch:
		l4g.Info("Received signal " + sig.String())
		return Stop()
	case <-app.shutdown:
		return nil
	}
}
