// Package app provides a pluggable web application framework with servlet lifecycle management.
//
// The app package implements a modular architecture where pluggable components called "servlets"
// can be registered and managed through a well-defined lifecycle. This enables building complex
// web applications with clear separation of concerns and dependency management.
//
// # Key Features
//
//   - Servlet Lifecycle Management: Initialize, Start, Stop phases with automatic ordering
//   - Event-Driven Architecture: Servlets can watch and respond to lifecycle events of other servlets
//   - Dependency Management: Express startup dependencies between servlets using Watchs()
//   - Graceful Shutdown: Proper cleanup and shutdown ordering
//   - Route Registration: Centralized route registration with middleware support
//   - Concurrent Safety: Thread-safe operations throughout the framework
//
// # Basic Usage
//
//	// Create application configuration
//	config := app.Config{
//	    Debug: true,
//	    Server: app.ServerConfig{
//	        // Server configuration
//	    },
//	}
//
//	// Initialize the application
//	app.Init(config)
//
//	// Register servlets
//	app.Use(&DatabaseServlet{}, &CacheServlet{}, &WebServlet{})
//
//	// Start the application (blocks until termination)
//	if err := app.Run(); err != nil {
//	    log.Fatal(err)
//	}
//
// # Servlet Dependencies
//
// Servlets can express dependencies using the Watchs() method:
//
//	func (ws *WebService) Start(ctx *app.RuntimeContext) error {
//	    // Wait for database and cache to be ready
//	    <-ctx.Watchs(app.Started, "database", "cache")
//
//	    // Now safe to use database and cache
//	    return ws.setupRoutes()
//	}
//
// # Lifecycle Stages
//
//   - Unknown: Undefined state
//   - Initialized: Servlet has been initialized
//   - Started: Servlet is running and ready
//   - Stopped: Servlet has been stopped and cleaned up
//
// # Global vs Instance Usage
//
// The package provides both global convenience functions (app.Init, app.Use, etc.)
// and instance-based usage for better testing and multiple instances:
//
//	// Global usage (simple)
//	app.Init(config)
//	app.Use(servlet1, servlet2)
//	app.Run()
//
//	// Instance usage (better for testing)
//	instance := app.New(config)
//	instance.Use(servlet1, servlet2)
//	instance.Start()
//	defer instance.Stop()
package app

import (
	"errors"
)

var (
	// ErrAppAlreadyStarted indicates that the application has already been started
	// This error occurs when Start() is called multiple times on the same application instance
	ErrAppAlreadyStarted = errors.New("app: server already started")
	// ErrServletAlreadyRegistered indicates that a servlet with the same name is already registered
	// Each servlet must have a unique name within an application instance
	ErrServletAlreadyRegistered = errors.New("app: servlet already registered")
	// ErrInvalidAddr indicates an invalid server address configuration
	// This error occurs when the provided server address cannot be parsed or is malformed
	ErrInvalidAddr = errors.New("app: invalid server address")
)
