package app

import (
	"context"
	"crypto/tls"
	"io/fs"
	"log"
	"net"
	"time"

	"go-slim.dev/l4g"
	"go-slim.dev/slim"
)

// Config holds application configuration for all aspects of the web application.
// It provides centralized configuration for server settings, routing behavior,
// logging, and application-wide options.
//
// Example:
//
//	config := app.Config{
//	    Debug: true,
//	    Context: context.Background(),
//	    Server: app.ServerConfig{
//	        Addr: &net.TCPAddr{Port: 8080},
//	        ReadTimeout: 30 * time.Second,
//	        WriteTimeout: 30 * time.Second,
//	    },
//	    Routing: app.RoutingConfig{
//	        ErrorHandler: customErrorHandler,
//	        Middleware: []slim.MiddlewareFunc{loggingMiddleware},
//	    },
//	    Logger: customLogger,
//	}
type Config struct {
	// Context is the application context that will be passed to all servlets.
	// If nil, context.Background() will be used.
	Context context.Context
	// Debug enables debug mode throughout the application.
	// This typically enables verbose logging and development-friendly features.
	Debug bool
	// Server holds HTTP server configuration including timeouts, TLS settings,
	// and server limits. See ServerConfig for detailed options.
	Server ServerConfig
	// Routing holds routing and middleware configuration including custom handlers,
	// middleware chain, and content negotiation settings.
	Routing RoutingConfig
	// Logger is the application logger that will be used throughout the framework.
	// If nil, l4g.Default() will be used.
	Logger *l4g.Logger
	// HideBanner controls whether to display the application startup banner.
	// If true, the banner will not be printed when the application starts.
	HideBanner bool
}

// ServerConfig holds HTTP server configuration including network settings,
// timeouts, security options, and limits. All fields are optional - unset fields
// will use sensible defaults or environment variables.
//
// Example:
//
//	serverConfig := app.ServerConfig{
//	    Addr: &net.TCPAddr{Port: 8080},
//	    ReadTimeout: 30 * time.Second,
//	    WriteTimeout: 30 * time.Second,
//	    MaxHeaderBytes: 1 << 20, // 1MB
//	    TLSConfig: &tls.Config{
//	        MinVersion: tls.VersionTLS12,
//	    },
//	}
type ServerConfig struct {
	// Addr specifies the network address the server should listen on.
	// If nil, the server will use SERVER_ADDR and SERVER_PORT environment variables
	// (defaults to "0.0.0.0:1234").
	Addr net.Addr
	// MaxHeaderBytes limits the size of request headers in bytes.
	// This may need to be increased if accepting large cookies or headers.
	// If 0, uses SERVER_MAX_HEADER_BYTES environment variable or http.DefaultMaxHeaderBytes.
	MaxHeaderBytes int
	// ReadTimeout is the maximum duration for reading the entire request,
	// including the body. A zero value means no timeout.
	// If 0, uses SERVER_READ_TIMEOUT environment variable.
	ReadTimeout time.Duration
	// WriteTimeout is the maximum duration before timing out writes of the response.
	// A zero value means no timeout.
	// If 0, uses SERVER_WRITE_TIMEOUT environment variable.
	WriteTimeout time.Duration
	// IdleTimeout is the maximum amount of time to wait for the next request
	// when keep-alive connections are enabled. If 0, uses SERVER_IDLE_TIMEOUT.
	IdleTimeout time.Duration
	// TLSConfig optionally provides a TLS configuration for HTTPS.
	// Note that this value is cloned internally, so modifications after
	// configuration will not affect the server.
	TLSConfig *tls.Config
	// MultipartMemoryLimit limits the size of multipart form data (file uploads)
	// in bytes. If 0, no limit is imposed.
	MultipartMemoryLimit int64
	// Logger is the server-specific logger that overrides the application logger
	// for HTTP server operations. If nil, the application logger is used.
	Logger *log.Logger
}

// RoutingConfig holds routing and middleware configuration for customizing
// request handling, content negotiation, and routing behavior.
//
// Example:
//
//	routingConfig := app.RoutingConfig{
//	    ErrorHandler: customErrorHandler,
//	    Validator: &customValidator{},
//	    Middleware: []slim.MiddlewareFunc{
//	        loggingMiddleware,
//	        authMiddleware,
//	    },
//	    JSONPCallbacks: []string{"callback", "jsonp"},
//	    PrettyIndent: 2,
//	}
type RoutingConfig struct {
	// ErrorHandler is called for routing errors and panics.
	// If nil, the default error handler is used.
	ErrorHandler slim.ErrorHandlerFunc
	// Validator is used for request validation.
	// If nil, no validation is performed.
	Validator slim.Validator
	// Renderer is used for template rendering.
	// If nil, the default renderer is used.
	Renderer slim.Renderer
	// Filesystem provides access to static files.
	// If nil, no filesystem access is available.
	Filesystem fs.FS
	// JSONCodec handles JSON encoding/decoding.
	// If nil, the default JSON codec is used.
	JSONCodec slim.Codec
	// XMLCodec handles XML encoding/decoding.
	// If nil, the default XML codec is used.
	XMLCodec slim.Codec
	// PrettyIndent specifies the indentation for formatted JSON/XML output.
	// If 0, no pretty formatting is applied.
	PrettyIndent uint
	// JSONPCallbacks defines valid JSONP callback parameter names.
	// Empty slice disables JSONP support.
	JSONPCallbacks []string
	// RouterCreator creates a custom router instance.
	// If nil, the default router is used.
	RouterCreator func(s *slim.Slim) slim.Router
	// Middleware is the global middleware stack applied to all routes.
	// These are executed in order before route-specific middleware.
	Middleware []slim.MiddlewareFunc
	// Negotiator handles content negotiation for responses.
	// If nil, default content negotiation is used.
	Negotiator *slim.Negotiator
}

// touchKernel applies the configuration to the slim kernel instance.
// It configures both server-specific settings and routing configuration.
// This method is called internally during application startup.
func (c *Config) touchKernel(s *slim.Slim) {
	c.touchServerConfig(s)
	c.touchRoutingConfig(s)
}

// touchServerConfig applies server-specific configuration to the slim kernel.
// It configures multipart limits and server logging.
func (c *Config) touchServerConfig(s *slim.Slim) {
	if c.Server.MultipartMemoryLimit > 0 {
		s.MultipartMemoryLimit = c.Server.MultipartMemoryLimit
	}
	if c.Server.Logger != nil {
		s.StdLogger = c.Server.Logger
	}
}

// touchRoutingConfig applies routing and middleware configuration to the slim kernel.
// It configures error handling, validation, rendering, codecs, middleware stack,
// and content negotiation settings.
func (c *Config) touchRoutingConfig(s *slim.Slim) {
	if c.Routing.ErrorHandler != nil {
		s.ErrorHandler = c.Routing.ErrorHandler
	}
	if c.Routing.Validator != nil {
		s.Validator = c.Routing.Validator
	}
	if c.Routing.Renderer != nil {
		s.Renderer = c.Routing.Renderer
	}
	if c.Routing.Filesystem != nil {
		s.Filesystem = c.Routing.Filesystem
	}
	if c.Routing.JSONCodec != nil {
		s.JSONCodec = c.Routing.JSONCodec
	}
	if c.Routing.XMLCodec != nil {
		s.XMLCodec = c.Routing.XMLCodec
	}
	if len(c.Routing.JSONPCallbacks) > 0 {
		s.JSONPCallbacks = c.Routing.JSONPCallbacks[:]
	}
	if c.Routing.RouterCreator != nil {
		s.ResetRouterCreator(c.Routing.RouterCreator)
	}
	if len(c.Routing.Middleware) > 0 {
		s.Use(c.Routing.Middleware...)
	}
	if c.Routing.Negotiator != nil {
		s.SetNegotiator(c.Routing.Negotiator)
	}
}
