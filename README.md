# app

[简体中文](README.zh-Hans.md)

A pluggable web application framework with servlet lifecycle management.

## Features

- **Servlet Lifecycle Management** - Initialize, Start, Stop phases with automatic ordering
- **Event-Driven Architecture** - Servlets can watch and respond to lifecycle events
- **Dependency Management** - Express startup dependencies between servlets using `Watchs()`
- **Graceful Shutdown** - Proper cleanup and shutdown ordering
- **Route Registration** - Centralized route registration with middleware support
- **Concurrent Safety** - Thread-safe operations throughout the framework

## Installation

```bash
go get go-slim.dev/app
```

## Quick Start

```go
package main

import (
    "net"
    "go-slim.dev/app"
    "go-slim.dev/slim"
)

// Define a servlet
type MyServlet struct{}

func (s *MyServlet) Name() string     { return "my-servlet" }
func (s *MyServlet) Priority() int    { return 10 }

func (s *MyServlet) Init(ctx *app.InitialContext) error {
    // Register routes
    ctx.Routes(app.ControllerFunc(func(r slim.RouteCollector) {
        r.GET("/hello", func(c slim.Context) error {
            return c.String(200, "Hello, World!")
        })
    }))
    return nil
}

func (s *MyServlet) Start(ctx *app.RuntimeContext) error {
    // Start background services
    return nil
}

func (s *MyServlet) Stop() error {
    // Cleanup resources
    return nil
}

func main() {
    // Configure application
    config := app.Config{
        Server: app.ServerConfig{
            Addr: &net.TCPAddr{Port: 8080},
        },
    }

    // Initialize
    app.Init(config)

    // Register servlet
    app.Use(&MyServlet{})

    // Run (blocks until termination)
    if err := app.Run(); err != nil {
        panic(err)
    }
}
```

## Servlet Lifecycle

Servlets follow a three-phase lifecycle:

### 1. Init Phase

Called during application initialization. Use this to:

- Register middleware
- Define routes
- Set up resources that don't require other servlets

```go
func (s *MyServlet) Init(ctx *app.InitialContext) error {
    ctx.Use(myMiddleware)
    ctx.Routes(app.ControllerFunc(func(r slim.RouteCollector) {
        r.GET("/api", s.handleAPI)
    }))
    return nil
}
```

### 2. Start Phase

Called after all servlets are initialized. Use this to:

- Start background services
- Establish connections
- Wait for dependencies (asynchronously)

```go
func (s *MyServlet) Start(ctx *app.RuntimeContext) error {
    // Don't block Start() - wait for dependencies asynchronously
    waitChan := ctx.Watchs(app.Started, "database", "cache")

    go func() {
        select {
        case <-ctx.Done():
            return
        case <-waitChan:
            // Dependencies ready, safe to use them now
            s.startWorker()
        }
    }()

    return nil
}
```

### 3. Stop Phase

Called during shutdown. Use this to:

- Close connections
- Stop background services
- Clean up resources

```go
func (s *MyServlet) Stop() error {
    return s.cleanup()
}
```

## Dependency Management

Servlets can express dependencies using the `Watchs()` method. **Important:** Don't block `Start()` - wait asynchronously:

```go
func (ws *WebServlet) Start(ctx *app.RuntimeContext) error {
    // Don't block - wait for dependencies asynchronously
    waitChan := ctx.Watchs(app.Started, "database", "cache")

    go func() {
        select {
        case <-ctx.Done():
            // Context cancelled
            return
        case <-waitChan:
            // Dependencies ready
            ws.initialize()
        }
    }()

    return nil
}
```

### Lifecycle Stages

- `Unknown` - Initial state
- `Initialized` - After Init() completes
- `Started` - After Start() completes
- `Stopped` - After Stop() completes

## Priority-Based Ordering

Servlets are started in ascending priority order:

```go
type DatabaseServlet struct{}
func (s *DatabaseServlet) Priority() int { return 10 }

type CacheServlet struct{}
func (s *CacheServlet) Priority() int { return 20 }

type WebServlet struct{}
func (s *WebServlet) Priority() int { return 30 }

// Startup order: Database -> Cache -> Web
```

## Configuration

```go
config := app.Config{
    Debug: true,
    Context: context.Background(),
    Logger: customLogger,

    Server: app.ServerConfig{
        Addr:                 &net.TCPAddr{Port: 8080},
        ReadTimeout:          30 * time.Second,
        WriteTimeout:         30 * time.Second,
        MultipartMemoryLimit: 10 << 20, // 10MB
    },

    Routing: app.RoutingConfig{
        ErrorHandler: customErrorHandler,
        Middleware:   []slim.MiddlewareFunc{logger, recovery},
        Validator:    customValidator,
        Renderer:     customRenderer,
    },
}
```

## Global API vs Instance API

### Global API (Convenience)

```go
app.Init(config)
app.Use(&MyServlet{})
app.Run()
```

### Instance API (Better for Testing)

```go
a := app.New(config)
a.Use(&MyServlet{})
if err := a.Start(); err != nil {
    log.Fatal(err)
}
defer a.Stop()
```

## Error Handling

The package defines several error types:

- `ErrAppAlreadyStarted` - App has already started
- `ErrServletAlreadyRegistered` - Servlet name conflict

```go
if err := app.Use(&MyServlet{}); err != nil {
    if errors.Is(err, app.ErrAppAlreadyStarted) {
        // Handle startup conflict
    }
}
```

## Testing

```go
func TestMyServlet(t *testing.T) {
    config := app.Config{
        Server: app.ServerConfig{
            Addr: &net.TCPAddr{Port: 0}, // Auto-assign port
        },
    }

    a := app.New(config)
    a.Use(&MyServlet{})

    if err := a.Start(); err != nil {
        t.Fatal(err)
    }
    defer a.Stop()

    // Test your servlet...
}
```

## License

MIT
