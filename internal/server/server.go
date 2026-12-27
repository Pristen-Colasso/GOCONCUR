package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
)

// Config holds server configuration.
type Config struct {
	Addr           string
	StorageDir     string
	DiagEngine     *analyzer.DiagnosticEngine
	AllowedOrigins []string
}

// Server wraps the HTTP server and its dependencies.
type Server struct {
	cfg                    Config
	httpServer             *http.Server
	mux                    *http.ServeMux
	handleStatus           func(w http.ResponseWriter, r *http.Request)
	handleListSnapshots    func(w http.ResponseWriter, r *http.Request)
	handleGetSnapshot      func(w http.ResponseWriter, r *http.Request)
	handleCompareSnapshots func(w http.ResponseWriter, r *http.Request)
	handleDiagnose         func(w http.ResponseWriter, r *http.Request)
	handleGetProfile       func(w http.ResponseWriter, r *http.Request)
}

// New creates a new API server.
func New(cfg Config) *Server {
	mux := http.NewServeMux()
	s := &Server{
		cfg: cfg,
		mux: mux,
	}

	// Register routes (Go 1.22+ supports method and path matching)
	mux.HandleFunc("GET /api/v1/status", s.serveStatus)
	mux.HandleFunc("GET /api/v1/snapshots", s.serveListSnapshots)
	mux.HandleFunc("GET /api/v1/snapshots/{id}", s.serveGetSnapshot)
	mux.HandleFunc("GET /api/v1/snapshots/compare", s.serveCompareSnapshots)
	mux.HandleFunc("GET /api/v1/diagnose", s.serveDiagnose)
	mux.HandleFunc("GET /api/v1/snapshots/{id}/profile", s.serveGetProfile)

	// Apply CORS middleware
	handler := corsMiddleware(s.mux, cfg.AllowedOrigins)

	s.httpServer = &http.Server{
		Addr:         cfg.Addr,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return s
}

// Start runs the server. It blocks until the server is shut down.
func (s *Server) Start() error {
	fmt.Printf("🚀 Goconcur API server listening on http://%s\n", s.cfg.Addr)
	if err := s.httpServer.ListenAndServe(); err != http.ErrServerClosed {
		return fmt.Errorf("server failed: %w", err)
	}
	return nil
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// corsMiddleware adds CORS headers to responses.
func corsMiddleware(next http.Handler, allowedOrigins []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allow := false
		for _, o := range allowedOrigins {
			if o == "*" || o == origin {
				allow = true
				break
			}
		}

		if allow {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
