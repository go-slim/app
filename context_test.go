package app

import (
	"context"
	"testing"
	"time"

	"go-slim.dev/slim"
)

func TestLifecycle(t *testing.T) {
	tests := []struct {
		name  string
		stage Lifecycle
	}{
		{"Unknown", Unknown},
		{"Initialized", Initialized},
		{"Started", Started},
		{"Stopped", Stopped},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.stage < Unknown || tt.stage > Stopped {
				t.Errorf("Invalid lifecycle stage: %v", tt.stage)
			}
		})
	}
}

func TestRuntimeContext(t *testing.T) {
	app := New(testConfig())
	servlet := &testServlet{name: "test", priority: 10}

	ctx := &RuntimeContext{
		Context: context.Background(),
		app:     app,
		serv:    servlet,
		stage:   Unknown,
		events:  make(map[Lifecycle]map[string][]func()),
	}

	if got := ctx.Servlet(); got != "test" {
		t.Errorf("Servlet() = %v, want %v", got, "test")
	}

	if got := ctx.Stage(); got != Unknown {
		t.Errorf("Stage() = %v, want %v", got, Unknown)
	}
}

func TestRuntimeContextSetState(t *testing.T) {
	app := New(testConfig())
	servlet := &testServlet{name: "test", priority: 10}

	ctx := &RuntimeContext{
		Context: context.Background(),
		app:     app,
		serv:    servlet,
		stage:   Unknown,
		events:  make(map[Lifecycle]map[string][]func()),
	}

	ctx.setState(Initialized)
	if ctx.Stage() != Initialized {
		t.Errorf("After setState(Initialized), stage = %v, want %v", ctx.Stage(), Initialized)
	}

	ctx.setState(Started)
	if ctx.Stage() != Started {
		t.Errorf("After setState(Started), stage = %v, want %v", ctx.Stage(), Started)
	}

	// Test backward progression (should be ignored)
	ctx.setState(Initialized)
	if ctx.Stage() != Started {
		t.Errorf("Stage should remain Started after backward setState, got %v", ctx.Stage())
	}
}

func TestRuntimeContextEmit(t *testing.T) {
	app := New(testConfig())
	servlet := &testServlet{name: "test", priority: 10}

	ctx := &RuntimeContext{
		Context: context.Background(),
		app:     app,
		serv:    servlet,
		stage:   Unknown,
		events:  make(map[Lifecycle]map[string][]func()),
	}

	called := false
	callback := func() {
		called = true
	}

	if ctx.events[Started] == nil {
		ctx.events[Started] = make(map[string][]func())
	}

	eventList := ctx.events[Started]["other-servlet"]
	eventList = append(eventList, callback)
	ctx.events[Started]["other-servlet"] = eventList

	ctx.emit(Started, "other-servlet")

	if !called {
		t.Error("Callback was not called")
	}

	if _, exists := ctx.events[Started]["other-servlet"]; exists {
		t.Error("Callback was not cleaned up after emission")
	}
}

func TestRuntimeContextWatchs(t *testing.T) {
	app := New(testConfig())
	servlet := &testServlet{name: "test", priority: 10}

	ctx := &RuntimeContext{
		Context: context.Background(),
		app:     app,
		serv:    servlet,
		stage:   Unknown,
		events:  make(map[Lifecycle]map[string][]func()),
	}

	// Test empty servlets list
	done := ctx.Watchs(Started)
	select {
	case <-done:
		// Should be immediately closed
	default:
		t.Error("Channel should be immediately closed for empty servlets list")
	}

	// Test normal case
	done = ctx.Watchs(Started, "servlet1", "servlet2")

	// Should not be closed yet
	select {
	case <-done:
		t.Error("Channel should not be closed yet")
	case <-time.After(10 * time.Millisecond):
		// Expected
	}

	// Simulate servlet1 reaching Started stage
	ctx.emit(Started, "servlet1")

	// Still should not be closed
	select {
	case <-done:
		t.Error("Channel should not be closed yet")
	case <-time.After(10 * time.Millisecond):
		// Expected
	}

	// Simulate servlet2 reaching Started stage
	ctx.emit(Started, "servlet2")

	// Should be closed now
	select {
	case <-done:
		// Expected
	case <-time.After(100 * time.Millisecond):
		t.Error("Channel should be closed by now")
	}
}

func TestInitialContext(t *testing.T) {
	app := New(testConfig())
	servlet := &testServlet{name: "test", priority: 10}

	runtimeCtx := &RuntimeContext{
		Context: context.Background(),
		app:     app,
		serv:    servlet,
		stage:   Unknown,
		events:  make(map[Lifecycle]map[string][]func()),
	}

	simpleServlet := &simpleServlet{
		Servlet: servlet,
		ctx:     runtimeCtx,
	}

	ctx := InitialContext{
		RuntimeContext: runtimeCtx,
		serv:           simpleServlet,
	}

	// Test Use method
	testMiddleware := func(c slim.Context, next slim.HandlerFunc) error {
		return next(c)
	}

	ctx.Use(testMiddleware)
	if len(simpleServlet.middleware) != 1 {
		t.Errorf("Expected 1 middleware, got %d", len(simpleServlet.middleware))
	}

	// Test Routes method
	ctrl := &testController{}
	ctx.Routes(ctrl)
	if len(simpleServlet.routes) != 1 {
		t.Errorf("Expected 1 route registration, got %d", len(simpleServlet.routes))
	}

	// Test Hosts method
	ctx.Hosts("example.com", ctrl)
	if len(simpleServlet.routes) != 2 {
		t.Errorf("Expected 2 route registrations, got %d", len(simpleServlet.routes))
	}
}

// Mock implementations
type testServlet struct {
	name     string
	priority int
}

func (m *testServlet) Name() string {
	return m.name
}

func (m *testServlet) Priority() int {
	return m.priority
}

func (m *testServlet) Init(ctx *InitialContext) error {
	return nil
}

func (m *testServlet) Start(ctx *RuntimeContext) error {
	return nil
}

func (m *testServlet) Stop() error {
	return nil
}

type testController struct {
	name   string
	prefix string
}

func (m *testController) RoutePrefix() string {
	return m.prefix
}

func (m *testController) InitRoutes(r slim.RouteCollector) {
	// Do nothing for testing
}
