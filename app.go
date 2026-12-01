package main

import (
	"context"
	"runtime"
)

// App holds the application lifecycle context and core metadata.
type App struct {
	ctx context.Context
}

// NewApp creates a new App instance.
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetAppInfo returns basic runtime information about the application.
func (a *App) GetAppInfo() map[string]string {
	return map[string]string{
		"name":    "阳哥开发工具箱",
		"version": "1.0.0",
		"os":      runtime.GOOS,
		"arch":    runtime.GOARCH,
	}
}
