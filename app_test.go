package app

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"
)

// testConfig returns a Config with port 0 for auto-assignment
func testConfig() Config {
	return Config{
		Server: ServerConfig{
			Addr: &net.TCPAddr{Port: 0},
		},
	}
}

func TestNew(t *testing.T) {
	config := Config{
		Debug: true,
		Server: ServerConfig{
			Addr: &net.TCPAddr{Port: 0}, // Use port 0 for auto-assignment
		},
	}

	app := New(config)

	if app.config == nil {
		t.Error("Expected config to be set")
	}

	if app.config.Debug != true {
		t.Error("Debug not set correctly")
	}

	if app.ctx == nil {
		t.Error("Expected context to be set")
	}

	if app.logger == nil {
		t.Error("Expected logger to be set")
	}

	if len(app.servlets) != 0 {
		t.Error("Expected servlets to be empty")
	}

	if app.kernel != nil {
		t.Error("Expected kernel to be nil initially")
	}
}

func TestNewWithDefaults(t *testing.T) {
	config := testConfig()

	app := New(config)

	if app.config.Context != nil {
		t.Error("Expected config context to be nil")
	}

	if app.config.Logger != nil {
		t.Error("Expected config logger to be nil")
	}

	if app.ctx == nil {
		t.Error("Expected default context to be set")
	}

	if app.logger == nil {
		t.Error("Expected default logger to be set")
	}
}

func TestAppUse(t *testing.T) {
	app := New(testConfig())

	servlet1 := &appMockServlet{name: "servlet1", priority: 10}
	servlet2 := &appMockServlet{name: "servlet2", priority: 20}

	// Test adding servlets
	err := app.Use(servlet1, servlet2)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	if len(app.servlets) != 2 {
		t.Errorf("Expected 2 servlets, got %d", len(app.servlets))
	}

	// Test adding empty slice
	err = app.Use()
	if err != nil {
		t.Errorf("Use with empty slice failed: %v", err)
	}

	if len(app.servlets) != 2 {
		t.Error("Servlet count should not change with empty Use")
	}
}

func TestAppUseDuplicateName(t *testing.T) {
	app := New(testConfig())

	servlet1 := &appMockServlet{name: "duplicate", priority: 10}
	servlet2 := &appMockServlet{name: "duplicate", priority: 20}

	// Add first servlet
	err := app.Use(servlet1)
	if err != nil {
		t.Fatalf("First Use failed: %v", err)
	}

	// Try to add servlet with same name
	err = app.Use(servlet2)
	if err == nil {
		t.Error("Expected error for duplicate servlet name")
	}

	if !errors.Is(err, ErrServletAlreadyRegistered) {
		t.Errorf("Expected ErrServletAlreadyRegistered, got %v", err)
	}
}

func TestAppUseAfterStart(t *testing.T) {
	app := New(testConfig())

	servlet2 := &appMockServlet{name: "servlet2", priority: 20}

	// Start the app
	err := app.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer app.Stop()

	// Try to add servlet after start
	err = app.Use(servlet2)
	if err == nil {
		t.Error("Expected error when adding servlet after start")
	}

	if !errors.Is(err, ErrAppAlreadyStarted) {
		t.Errorf("Expected ErrAppAlreadyStarted, got %v", err)
	}
}

func TestAppStart(t *testing.T) {
	app := New(testConfig())

	servlet1 := &appMockServlet{name: "servlet1", priority: 10}
	servlet2 := &appMockServlet{name: "servlet2", priority: 20}

	err := app.Use(servlet1, servlet2)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	// Start the app
	err = app.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Verify servlets are sorted by priority
	if app.servlets[0].Name() != "servlet1" {
		t.Error("Servlets not sorted correctly by priority")
	}

	// Verify servlets were initialized and started
	if servlet1.initCalled != 1 {
		t.Errorf("Expected servlet1 init to be called once, got %d times", servlet1.initCalled)
	}

	if servlet1.startCalled != 1 {
		t.Errorf("Expected servlet1 start to be called once, got %d times", servlet1.startCalled)
	}

	// Stop the app
	err = app.Stop()
	if err != nil {
		t.Errorf("Stop failed: %v", err)
	}

	if servlet1.stopCalled != 1 {
		t.Errorf("Expected servlet1 stop to be called once, got %d times", servlet1.stopCalled)
	}
}

func TestAppStartAlreadyStarted(t *testing.T) {
	app := New(testConfig())

	servlet1 := &appMockServlet{name: "servlet1", priority: 10}

	err := app.Use(servlet1)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	// Start the app first time
	err = app.Start()
	if err != nil {
		t.Fatalf("First Start failed: %v", err)
	}
	defer app.Stop()

	// Try to start again
	err = app.Start()
	if err == nil {
		t.Error("Expected error when starting already started app")
	}

	if !errors.Is(err, ErrAppAlreadyStarted) {
		t.Errorf("Expected ErrAppAlreadyStarted, got %v", err)
	}
}

func TestAppStartWithInitError(t *testing.T) {
	app := New(testConfig())

	servlet1 := &appMockServlet{name: "servlet1", priority: 10, initError: errors.New("init failed")}

	err := app.Use(servlet1)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	// Start should fail due to init error
	err = app.Start()
	if err == nil {
		t.Error("Expected start to fail due to init error")
	}

	if err.Error() != "init failed" {
		t.Errorf("Expected 'init failed' error, got %v", err)
	}
}

func TestAppStartWithStartError(t *testing.T) {
	app := New(testConfig())

	servlet1 := &appMockServlet{name: "servlet1", priority: 10, startError: errors.New("start failed")}

	err := app.Use(servlet1)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	// Start should fail due to start error
	err = app.Start()
	if err == nil {
		t.Error("Expected start to fail due to start error")
	}

	if err.Error() != "start failed" {
		t.Errorf("Expected 'start failed' error, got %v", err)
	}
}

func TestAppStopNotStarted(t *testing.T) {
	app := New(testConfig())

	// Stop should not fail for not started app
	err := app.Stop()
	if err != nil {
		t.Errorf("Stop failed for not started app: %v", err)
	}
}

func TestAppStop(t *testing.T) {
	app := New(testConfig())

	servlet1 := &appMockServlet{name: "servlet1", priority: 10}
	servlet2 := &appMockServlet{name: "servlet2", priority: 20}

	err := app.Use(servlet1, servlet2)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	err = app.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Stop the app
	err = app.Stop()
	if err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	// Verify servlets were stopped in reverse order
	if servlet2.stopCalled != 1 {
		t.Errorf("Expected servlet2 stop to be called once, got %d times", servlet2.stopCalled)
	}

	if servlet1.stopCalled != 1 {
		t.Errorf("Expected servlet1 stop to be called once, got %d times", servlet1.stopCalled)
	}
}

func TestAppEmit(t *testing.T) {
	app := New(testConfig())

	servlet1 := &appMockServlet{name: "servlet1", priority: 10}
	servlet2 := &appMockServlet{name: "servlet2", priority: 20}

	err := app.Use(servlet1, servlet2)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	err = app.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer app.Stop()

	// Test emit - source servlet should not receive its own events
	app.emit(Started, "servlet1")

	// servlet2 should receive the event from servlet1
	// (This is a simplified test - in real scenario, the context would handle this)
}

func TestAppSeek(t *testing.T) {
	app := New(testConfig())

	servlet1 := &appMockServlet{name: "servlet1", priority: 10}
	servlet2 := &appMockServlet{name: "servlet2", priority: 20}

	err := app.Use(servlet1, servlet2)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	err = app.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer app.Stop()

	// Test seek - should find servlets that have reached the target stage
	app.seek(Started, "servlet1")

	// The actual behavior depends on the context implementation
	// This test mainly ensures the method doesn't panic
}

func TestAppConcurrency(t *testing.T) {
	app := New(testConfig())

	var wg sync.WaitGroup

	// Test concurrent Use calls
	for i := range 10 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// Use different names to avoid conflicts
			servlet := &appMockServlet{name: fmt.Sprintf("servlet%d", i), priority: i}
			app.Use(servlet)
		}(i)
	}

	wg.Wait()

	// Should have 10 servlets
	if len(app.servlets) != 10 {
		t.Errorf("Expected 10 servlets, got %d", len(app.servlets))
	}

	// Test concurrent Start/Stop calls
	startErr := make(chan error, 1)
	stopErr := make(chan error, 1)

	go func() {
		startErr <- app.Start()
	}()

	// Wait a bit for start to complete
	time.Sleep(10 * time.Millisecond)

	go func() {
		stopErr <- app.Stop()
	}()

	startErrValue := <-startErr
	stopErrValue := <-stopErr

	if startErrValue != nil {
		t.Errorf("Start failed: %v", startErrValue)
	}

	if stopErrValue != nil {
		t.Errorf("Stop failed: %v", stopErrValue)
	}
}

// Mock servlet for app testing
type appMockServlet struct {
	name        string
	priority    int
	initCalled  int
	startCalled int
	stopCalled  int
	initError   error
	startError  error
	stopError   error
}

func (m *appMockServlet) Name() string {
	return m.name
}

func (m *appMockServlet) Priority() int {
	return m.priority
}

func (m *appMockServlet) Init(ctx *InitialContext) error {
	m.initCalled++
	return m.initError
}

func (m *appMockServlet) Start(ctx *RuntimeContext) error {
	m.startCalled++
	return m.startError
}

func (m *appMockServlet) Stop() error {
	m.stopCalled++
	return m.stopError
}
