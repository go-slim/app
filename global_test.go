package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"go-slim.dev/l4g"
)

func TestGlobalInit(t *testing.T) {
	// Save original global app
	originalApp := app
	defer func() { app = originalApp }()

	// Reset global app
	app = New(testConfig())

	// Test initialization
	config := Config{
		Debug:   true,
		Context: context.Background(),
		Logger:  l4g.Default(),
		Server: ServerConfig{
			Addr: &net.TCPAddr{Port: 0}, // Use port 0 for auto-assignment
		},
	}

	Init(config)

	if app.config.Debug != true {
		t.Error("Debug not set correctly")
	}

	if app.config.Context == nil {
		t.Error("Context not set correctly")
	}

	if app.config.Logger == nil {
		t.Error("Logger not set correctly")
	}
}

func TestGlobalUse(t *testing.T) {
	// Save original global app
	originalApp := app
	defer func() { app = originalApp }()

	// Reset global app
	app = New(testConfig())

	servlet1 := &appMockServlet{name: "global-servlet1", priority: 10}
	servlet2 := &appMockServlet{name: "global-servlet2", priority: 20}

	// Test Use function
	err := Use(servlet1, servlet2)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	if len(app.servlets) != 2 {
		t.Errorf("Expected 2 servlets, got %d", len(app.servlets))
	}
}

func TestGlobalStart(t *testing.T) {
	// Save original global app
	originalApp := app
	defer func() { app = originalApp }()

	// Reset global app
	app = New(testConfig())

	servlet1 := &appMockServlet{name: "global-servlet1", priority: 10}

	err := Use(servlet1)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	// Test Start function
	err = Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if servlet1.startCalled != 1 {
		t.Errorf("Expected servlet start to be called once, got %d times", servlet1.startCalled)
	}

	// Clean up
	err = Stop()
	if err != nil {
		t.Errorf("Stop failed: %v", err)
	}
}

func TestGlobalStop(t *testing.T) {
	// Save original global app
	originalApp := app
	defer func() { app = originalApp }()

	// Reset global app
	app = New(testConfig())

	servlet1 := &appMockServlet{name: "global-servlet1", priority: 10}

	err := Use(servlet1)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	err = Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Test Stop function
	err = Stop()
	if err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if servlet1.stopCalled != 1 {
		t.Errorf("Expected servlet stop to be called once, got %d times", servlet1.stopCalled)
	}
}

func TestGlobalStopNotStarted(t *testing.T) {
	// Save original global app
	originalApp := app
	defer func() { app = originalApp }()

	// Reset global app
	app = New(testConfig())

	// Test Stop function on not started app
	err := Stop()
	if err != nil {
		t.Errorf("Stop failed for not started app: %v", err)
	}
}

func TestGlobalRun(t *testing.T) {
	// Save original global app
	originalApp := app
	defer func() { app = originalApp }()

	// Reset global app
	app = New(testConfig())

	servlet1 := &appMockServlet{name: "global-servlet1", priority: 10}

	err := Use(servlet1)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	// Test Run function with timeout
	done := make(chan error, 1)
	go func() {
		done <- Run()
	}()

	// Wait a bit for the app to start
	time.Sleep(10 * time.Millisecond)

	// Simulate signal handling by stopping the app
	err = Stop()
	if err != nil {
		t.Errorf("Stop failed: %v", err)
	}

	// Wait for Run to complete
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run failed: %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Error("Run did not complete within timeout")
	}

	if servlet1.startCalled != 1 {
		t.Errorf("Expected servlet start to be called once, got %d times", servlet1.startCalled)
	}

	if servlet1.stopCalled != 1 {
		t.Errorf("Expected servlet stop to be called once, got %d times", servlet1.stopCalled)
	}
}

func TestGlobalRunStartError(t *testing.T) {
	// Save original global app
	originalApp := app
	defer func() { app = originalApp }()

	// Reset global app
	app = New(testConfig())

	servlet1 := &appMockServlet{name: "global-servlet1", priority: 10, startError: errors.New("start failed")}

	err := Use(servlet1)
	if err != nil {
		t.Fatalf("Use failed: %v", err)
	}

	// Test Run function with start error
	err = Run()
	if err == nil {
		t.Error("Expected Run to fail due to start error")
	}

	if err.Error() != "start failed" {
		t.Errorf("Expected 'start failed' error, got %v", err)
	}
}

func TestGlobalConcurrency(t *testing.T) {
	// Save original global app
	originalApp := app
	defer func() { app = originalApp }()

	// Reset global app
	app = New(testConfig())

	// Test concurrent global function calls
	var wg sync.WaitGroup

	// Test concurrent Init calls
	for i := range 10 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			config := testConfig()
			config.Debug = i%2 == 0 // Alternate debug setting
			config.Context = context.Background()
			Init(config)
		}(i)
	}

	// Test concurrent Use calls
	for i := range 10 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			servlet := &appMockServlet{name: fmt.Sprintf("servlet%d", i), priority: i}
			Use(servlet)
		}(i)
	}

	wg.Wait()

	// Should have 10 servlets
	if len(app.servlets) != 10 {
		t.Errorf("Expected 10 servlets, got %d", len(app.servlets))
	}

	// Test concurrent Start and Stop
	startDone := make(chan error, 1)
	stopDone := make(chan error, 1)

	go func() {
		startDone <- Start()
	}()

	// Wait for start to complete
	time.Sleep(10 * time.Millisecond)

	go func() {
		stopDone <- Stop()
	}()

	startErr := <-startDone
	stopErr := <-stopDone

	if startErr != nil {
		t.Errorf("Start failed: %v", startErr)
	}

	if stopErr != nil {
		t.Errorf("Stop failed: %v", stopErr)
	}
}

func TestGlobalPackageLevelState(t *testing.T) {
	// Test that the global app is properly initialized in init()
	if app == nil {
		t.Error("Global app should be initialized in init()")
	}

	if app.config == nil {
		t.Error("Global app should have config")
	}

	if app.started == nil {
		t.Error("Global app should have started channel")
	}

	if app.exit == nil {
		t.Error("Global app should have exit channel")
	}
}
