package app

import (
	"context"
	"testing"
)

func TestNewApp(t *testing.T) {
	app := NewApp()
	if app == nil {
		t.Errorf("NewApp() returned nil")
	}
}

func TestStartup(t *testing.T) {
	app := NewApp()
	ctx := context.Background()

	app.Startup(ctx)

	if app.ctx != ctx {
		t.Errorf("Startup() did not set ctx correctly, expected %v, got %v", ctx, app.ctx)
	}
}

func TestGreet(t *testing.T) {
	app := NewApp()
	name := "World"
	expected := "Hello World, It's show time!"

	result := app.Greet(name)
	if result != expected {
		t.Errorf("Greet() returned %q, expected %q", result, expected)
	}
}
