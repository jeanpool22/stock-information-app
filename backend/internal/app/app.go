package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type App struct {
	config       *Config
	dependencies *Dependencies
	server       *http.Server
}

func New() (*App, error) {
	app := &App{}

	if err := app.loadConfig(); err != nil {
		return nil, fmt.Errorf("error loading config: %w", err)
	}

	if err := app.initDependencies(); err != nil {
		return nil, fmt.Errorf("error initializing dependencies: %w", err)
	}

	if err := app.initServer(); err != nil {
		return nil, fmt.Errorf("error initializing server: %w", err)
	}

	return app, nil
}

func (a *App) loadConfig() error {
	log.Println("Loading configuration...")

	cfg, err := LoadConfig()
	if err != nil {
		return err
	}

	a.config = cfg
	a.printConfigInfo()

	return nil
}

func (a *App) printConfigInfo() {
	log.Printf("=== Stock Information App - Backend ===")
	log.Printf("Environment: %s", a.config.App.Environment)
	log.Printf("Log Level: %s", a.config.App.LogLevel)
	log.Printf("Server Port: %s", a.config.Server.Port)
	log.Printf("External API: %s", a.config.API.BaseURL)
}

func (a *App) initDependencies() error {
	deps, err := NewDependencies(a.config)
	if err != nil {
		return err
	}

	a.dependencies = deps
	return nil
}

func (a *App) initServer() error {
	srv, err := NewServer(a.config, a.dependencies)
	if err != nil {
		return err
	}

	a.server = srv
	return nil
}

func (a *App) Run() error {
	a.printServerInfo()

	errChan := make(chan error, 1)
	go func() {
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("server error: %w", err)
		}
	}()

	log.Println("Server started successfully")
	log.Println("Press Ctrl+C to stop")

	return a.waitForShutdown(errChan)
}

func (a *App) printServerInfo() {
	port := a.config.Server.Port
	log.Printf("Starting HTTP server on port %s...", port)
	log.Printf("Server URL: http://localhost:%s", port)
	log.Printf("Health Check: http://localhost:%s/health", port)
	log.Printf("API Stocks: http://localhost:%s/api/stocks", port)
	log.Printf("API Recommendations: http://localhost:%s/api/recommendations", port)
}

func (a *App) waitForShutdown(errChan <-chan error) error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return err
	case <-quit:
		log.Println("Shutdown signal received")
	}

	return a.Shutdown()
}

func (a *App) Shutdown() error {
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		log.Printf("Error during server shutdown: %v", err)
	}

	a.dependencies.Close()

	log.Println("Server stopped successfully")
	return nil
}
