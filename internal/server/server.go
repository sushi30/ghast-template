package server

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ghast/template/internal/database"
	"github.com/ghast/template/internal/handlers"
	"github.com/ghast/template/internal/i18n"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Config holds all configuration for the server
type Config struct {
	Port            string
	DatabasePath    string
	StaticFilesPath string
	LoadEnv         bool
}

// Server represents the web server with all its dependencies
type Server struct {
	config     Config
	db         *sql.DB
	router     chi.Router
	httpServer *http.Server
}

// New creates and initializes a new server instance
func New(cfg Config) (*Server, error) {
	// Initialize database
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		database.Close(db)
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}
	log.Println("Database migrations completed")

	// Initialize i18n
	i18nInstance, err := i18n.New()
	if err != nil {
		database.Close(db)
		return nil, fmt.Errorf("failed to initialize i18n: %w", err)
	}

	// Initialize handlers
	homeHandler := handlers.NewHomeHandler(db, i18nInstance)

	// Initialize example todo handler (REMOVE THIS IN YOUR ACTUAL APPLICATION)
	todoHandler := handlers.NewTodoHandler(db)

	// Set up chi router
	r := chi.NewRouter()

	// Chi middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(i18n.LanguageMiddleware(i18nInstance))

	// Register routes
	r.Get("/", homeHandler.Home)
	r.Get("/health", handlers.HealthCheck)

	// Register example todo routes (REMOVE THIS IN YOUR ACTUAL APPLICATION)
	todoHandler.RegisterRoutes(r)

	// Serve static files
	staticPath := cfg.StaticFilesPath
	if staticPath == "" {
		staticPath = "web/static"
	}
	fileServer := http.FileServer(http.Dir(staticPath))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	// Create HTTP server
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	return &Server{
		config:     cfg,
		db:         db,
		router:     r,
		httpServer: httpServer,
	}, nil
}

// Start begins listening for HTTP requests (blocking)
func (s *Server) Start() error {
	log.Printf("Starting server on :%s", s.config.Port)
	log.Printf("Visit http://localhost:%s", s.config.Port)
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down server gracefully...")

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	return database.Close(s.db)
}
