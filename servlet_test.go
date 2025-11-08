package app

import (
	"context"
	"errors"
	"testing"

	"go-slim.dev/slim"
)

func TestControllerFunc(t *testing.T) {
	// Test that ControllerFunc implements Controller interface
	var _ Controller = (*ControllerFunc)(nil)

	// Test RoutePrefix method
	ctrl := ControllerFunc(func(r slim.RouteCollector) {
		// No routes registered
	})

	if prefix := ctrl.RoutePrefix(); prefix != "" {
		t.Errorf("Expected empty prefix, got %s", prefix)
	}

	// Test InitRoutes method - should not panic
	called := false
	ctrlWithRoutes := ControllerFunc(func(r slim.RouteCollector) {
		called = true
	})

	ctrlWithRoutes.InitRoutes(&servletMockRouteCollector{})
	if !called {
		t.Error("InitRoutes was not called")
	}
}

func TestServletsSort(t *testing.T) {
	servlets := servlets{
		&simpleServlet{Servlet: &servletMockServlet{name: "high", priority: 100}},
		&simpleServlet{Servlet: &servletMockServlet{name: "low", priority: 1}},
		&simpleServlet{Servlet: &servletMockServlet{name: "medium", priority: 50}},
	}

	// Test Len method
	if got := servlets.Len(); got != 3 {
		t.Errorf("Expected Len() = 3, got %d", got)
	}

	// Test Less method
	if !servlets.Less(1, 0) { // low < high
		t.Error("Expected low priority servlet to be less than high priority")
	}

	if !servlets.Less(1, 2) { // low < medium
		t.Error("Expected low priority servlet to be less than medium priority")
	}

	if servlets.Less(0, 2) { // high < medium (should be false)
		t.Error("Expected high priority servlet to not be less than medium priority")
	}

	// Test Swap method
	servlets.Swap(0, 2)
	if servlets[0].Name() != "medium" || servlets[2].Name() != "high" {
		t.Error("Swap did not work correctly")
	}
}

func TestSimpleServlet(t *testing.T) {
	baseServlet := &servletMockServlet{
		name:     "test",
		priority: 10,
	}

	servlet := &simpleServlet{
		Servlet: baseServlet,
	}

	// Test that it delegates to base servlet
	if servlet.Name() != "test" {
		t.Errorf("Expected name 'test', got %s", servlet.Name())
	}

	if servlet.Priority() != 10 {
		t.Errorf("Expected priority 10, got %d", servlet.Priority())
	}
}

func TestSimpleServletLifecycle(t *testing.T) {
	baseServlet := &servletMockServlet{
		name:     "test",
		priority: 10,
	}

	app := New(testConfig())
	servlet := &simpleServlet{
		Servlet: baseServlet,
		ctx: &RuntimeContext{
			Context: context.Background(),
			app:     app,
			serv:    baseServlet,
			stage:   Unknown,
			events:  make(map[Lifecycle]map[string][]func()),
		},
	}

	// Test init
	if err := servlet.init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if servlet.ctx.Stage() != Initialized {
		t.Errorf("Expected stage to be Initialized, got %v", servlet.ctx.Stage())
	}

	// Test start
	if err := servlet.start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if servlet.ctx.Stage() != Started {
		t.Errorf("Expected stage to be Started, got %v", servlet.ctx.Stage())
	}

	// Test stop
	if err := servlet.stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if servlet.ctx.Stage() != Stopped {
		t.Errorf("Expected stage to be Stopped, got %v", servlet.ctx.Stage())
	}
}

func TestSimpleServletLifecycleErrors(t *testing.T) {
	tests := []struct {
		name       string
		initError  error
		startError error
		stopError  error
	}{
		{
			name:      "init error",
			initError: errors.New("init failed"),
		},
		{
			name:       "start error",
			startError: errors.New("start failed"),
		},
		{
			name:      "stop error",
			stopError: errors.New("stop failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseServlet := &servletMockServlet{
				name:       "test",
				priority:   10,
				initError:  tt.initError,
				startError: tt.startError,
				stopError:  tt.stopError,
			}

			app := New(testConfig())
			servlet := &simpleServlet{
				Servlet: baseServlet,
				ctx: &RuntimeContext{
					Context: context.Background(),
					app:     app,
					serv:    baseServlet,
					stage:   Unknown,
					events:  make(map[Lifecycle]map[string][]func()),
				},
			}

			// Test init
			if err := servlet.init(); err != tt.initError {
				if tt.initError != nil {
					t.Errorf("Expected init error %v, got %v", tt.initError, err)
				}
			}

			// Only test start if init didn't fail
			if tt.initError == nil {
				if err := servlet.start(); err != tt.startError {
					if tt.startError != nil {
						t.Errorf("Expected start error %v, got %v", tt.startError, err)
					}
				}

				// Only test stop if start didn't fail
				if tt.startError == nil {
					if err := servlet.stop(); err != tt.stopError {
						if tt.stopError != nil {
							t.Errorf("Expected stop error %v, got %v", tt.stopError, err)
						}
					}
				}
			}
		})
	}
}

// Mock implementations for testing
type servletMockServlet struct {
	name       string
	priority   int
	initError  error
	startError error
	stopError  error
}

func (m *servletMockServlet) Name() string {
	return m.name
}

func (m *servletMockServlet) Priority() int {
	return m.priority
}

func (m *servletMockServlet) Init(ctx *InitialContext) error {
	return m.initError
}

func (m *servletMockServlet) Start(ctx *RuntimeContext) error {
	return m.startError
}

func (m *servletMockServlet) Stop() error {
	return m.stopError
}

type servletMockRouteCollector struct{}

func (m *servletMockRouteCollector) Use(middleware ...slim.MiddlewareFunc)   {}
func (m *servletMockRouteCollector) Group(group func(r slim.RouteCollector)) {}
func (m *servletMockRouteCollector) GET(path string, handler slim.HandlerFunc) slim.Route {
	return nil
}
func (m *servletMockRouteCollector) POST(path string, handler slim.HandlerFunc) slim.Route {
	return nil
}
func (m *servletMockRouteCollector) PUT(path string, handler slim.HandlerFunc) slim.Route {
	return nil
}
func (m *servletMockRouteCollector) DELETE(path string, handler slim.HandlerFunc) slim.Route {
	return nil
}
func (m *servletMockRouteCollector) PATCH(path string, handler slim.HandlerFunc) slim.Route {
	return nil
}
func (m *servletMockRouteCollector) OPTIONS(path string, handler slim.HandlerFunc) slim.Route {
	return nil
}
func (m *servletMockRouteCollector) HEAD(path string, handler slim.HandlerFunc) slim.Route {
	return nil
}
func (m *servletMockRouteCollector) Route(prefix string, group func(r slim.RouteCollector)) {}
func (m *servletMockRouteCollector) Static(prefix, root string) slim.Route                  { return nil }
func (m *servletMockRouteCollector) File(path, file string) slim.Route                      { return nil }

// Missing methods for RouteCollector interface
func (m *servletMockRouteCollector) Any(pattern string, handler slim.HandlerFunc) slim.Route {
	return nil
}

func (m *servletMockRouteCollector) Handle(method, pattern string, handler slim.HandlerFunc) slim.Route {
	return nil
}

func (m *servletMockRouteCollector) Some(methods []string, pattern string, handler slim.HandlerFunc) slim.Route {
	return nil
}

func (m *servletMockRouteCollector) CONNECT(pattern string, handler slim.HandlerFunc) slim.Route {
	return nil
}

// Additional interface methods
func (m *servletMockRouteCollector) Prefix() string {
	return ""
}

func (m *servletMockRouteCollector) Parent() slim.RouteCollector {
	return nil
}

func (m *servletMockRouteCollector) Router() slim.Router {
	return nil
}

// Additional HTTP methods
func (m *servletMockRouteCollector) TRACE(pattern string, handler slim.HandlerFunc) slim.Route {
	return nil
}

// Error handler methods
func (m *servletMockRouteCollector) UseErrorHandler(handler slim.ErrorHandler) {}
func (m *servletMockRouteCollector) OnError(handlers ...slim.HandlerFunc)      {}

// MiddlewareComposer interface
func (m *servletMockRouteCollector) Compose() slim.MiddlewareFunc {
	return func(c slim.Context, next slim.HandlerFunc) error {
		return next(c)
	}
}

// Middleware() method for MiddlewareComposer interface
func (m *servletMockRouteCollector) Middleware() []slim.MiddlewareFunc {
	return nil
}
