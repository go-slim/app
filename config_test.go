package app

import (
	"context"
	"crypto/tls"
	"io"
	"log"
	"net"
	"os"
	"testing"
	"time"

	"go-slim.dev/l4g"
	"go-slim.dev/slim"
)

func TestConfigDefaults(t *testing.T) {
	config := Config{}

	if config.Context != nil {
		t.Errorf("Expected nil context, got %v", config.Context)
	}

	if config.Debug {
		t.Error("Expected Debug to be false")
	}

	if config.Logger != nil {
		t.Errorf("Expected nil logger, got %v", config.Logger)
	}
}

func TestConfigWithValues(t *testing.T) {
	ctx := context.Background()
	logger := l4g.Default()

	config := Config{
		Context: ctx,
		Debug:   true,
		Server: ServerConfig{
			Addr:         &net.TCPAddr{Port: 0}, // Use port 0 for auto-assignment
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
		},
		Routing: RoutingConfig{
			ErrorHandler: func(c slim.Context, err error) {
				c.String(500, err.Error())
			},
		},
		Logger: logger,
	}

	if config.Context != ctx {
		t.Error("Context not set correctly")
	}

	if !config.Debug {
		t.Error("Debug not set to true")
	}

	if config.Server.Addr == nil {
		t.Error("Server address not set")
	}

	if config.Logger != logger {
		t.Error("Logger not set correctly")
	}
}

func TestServerConfig(t *testing.T) {
	addr := &net.TCPAddr{Port: 0} // Use port 0 for auto-assignment
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	logger := log.New(os.Stdout, "test: ", log.LstdFlags)

	serverConfig := ServerConfig{
		Addr:                 addr,
		MaxHeaderBytes:       1 << 20, // 1MB
		ReadTimeout:          30 * time.Second,
		WriteTimeout:         30 * time.Second,
		IdleTimeout:          60 * time.Second,
		TLSConfig:            tlsConfig,
		MultipartMemoryLimit: 10 << 20, // 10MB
		Logger:               logger,
	}

	if serverConfig.Addr != addr {
		t.Error("Address not set correctly")
	}

	if serverConfig.MaxHeaderBytes != 1<<20 {
		t.Error("MaxHeaderBytes not set correctly")
	}

	if serverConfig.ReadTimeout != 30*time.Second {
		t.Error("ReadTimeout not set correctly")
	}

	if serverConfig.TLSConfig != tlsConfig {
		t.Error("TLSConfig not set correctly")
	}

	if serverConfig.Logger != logger {
		t.Error("Logger not set correctly")
	}
}

func TestRoutingConfig(t *testing.T) {
	errorHandler := func(c slim.Context, err error) {
		c.String(500, err.Error())
	}

	validator := &mockValidator{}
	renderer := &mockRenderer{}

	routingConfig := RoutingConfig{
		ErrorHandler:   errorHandler,
		Validator:      validator,
		Renderer:       renderer,
		PrettyIndent:   2,
		JSONPCallbacks: []string{"callback", "jsonp"},
		Middleware:     []slim.MiddlewareFunc{mockMiddleware},
	}

	if routingConfig.ErrorHandler == nil {
		t.Error("ErrorHandler not set")
	}

	if routingConfig.Validator != validator {
		t.Error("Validator not set correctly")
	}

	if routingConfig.Renderer != renderer {
		t.Error("Renderer not set correctly")
	}

	if routingConfig.PrettyIndent != 2 {
		t.Error("PrettyIndent not set correctly")
	}

	if len(routingConfig.JSONPCallbacks) != 2 {
		t.Error("JSONPCallbacks not set correctly")
	}

	if len(routingConfig.Middleware) != 1 {
		t.Error("Middleware not set correctly")
	}
}

func TestConfigTouchKernel(t *testing.T) {
	config := Config{
		Server: ServerConfig{
			Addr:                 &net.TCPAddr{Port: 0}, // Use port 0 for auto-assignment
			MultipartMemoryLimit: 5 << 20,               // 5MB
		},
		Routing: RoutingConfig{
			ErrorHandler: func(c slim.Context, err error) {
				c.String(500, err.Error())
			},
			Middleware: []slim.MiddlewareFunc{configMockMiddleware},
		},
	}

	// Create a real slim instance for testing
	s := slim.New()

	// This test ensures the methods don't panic and properly configure the kernel
	config.touchKernel(s)

	// Verify some settings were applied
	if s.MultipartMemoryLimit != 5<<20 {
		t.Errorf("Expected MultipartMemoryLimit to be %d, got %d", 5<<20, s.MultipartMemoryLimit)
	}
}

// Mock implementations for testing
type mockValidator struct{}

func (v *mockValidator) Validate(i interface{}) error {
	return nil
}

type mockRenderer struct{}

func (r *mockRenderer) Render(c slim.Context, w io.Writer, name string, data any) error {
	return nil
}

func configMockMiddleware(c slim.Context, next slim.HandlerFunc) error {
	return next(c)
}

// mockMiddleware is a simple middleware that does nothing
func mockMiddleware(c slim.Context, next slim.HandlerFunc) error {
	return next(c)
}
