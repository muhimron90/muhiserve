// Package server
package server

import (
	"context"
	"fmt"
	"log/slog"
	"muhiserve/config"
	"muhiserve/middleware"
	"muhiserve/staticfile"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Server represents an HTTP server for static files
type Server struct {
	config        *config.Config
	logger        *slog.Logger
	httpServer    *http.Server
	staticHandler *staticfile.StaticFileHandler
}

// New creates a new Server instance
func New(cfg *config.Config, logger *slog.Logger) *Server {
	staticHandler := staticfile.NewStaticFileHandler(cfg)
	return &Server{
		config:        cfg,
		logger:        logger,
		staticHandler: staticHandler,
	}
}

// SetupRoutes configures the HTTP routes with middleware
func (s *Server) SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", s.healthCheck)

	// Cache stats endpoint (could be protected in production)
	mux.HandleFunc("/admin/cache/stats", s.cacheStats)
	mux.HandleFunc("/admin/cache/clear", s.clearCache)

	// Static file handler
	mux.Handle("/", s.staticHandler)

	// Apply middleware
	var handler http.Handler = mux

	// Recovery middleware should be first to catch all panics
	handler = middleware.Recovery(s.logger)(handler)

	if s.config.EnableLogging {
		handler = middleware.Logger(s.logger)(handler)
	}

	if s.config.EnableCORS {
		handler = middleware.CORS(middleware.DefaultCORSConfig())(handler)
	}

	// Gzip compression for text-based content
	if s.config.EnableGzip {
		handler = middleware.Gzip(6)(handler)
	}

	return handler
}

// Start begins listening and serving HTTP requests
func (s *Server) Start(h http.Handler) error {
	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)

	s.httpServer = &http.Server{
		Addr:           addr,
		Handler:        h,
		ReadTimeout:    s.config.ReadTimeout,
		WriteTimeout:   s.config.WriteTimeout,
		IdleTimeout:    s.config.IdleTimeout,
		MaxHeaderBytes: s.config.MaxHeaderBytes,
	}

	serverCtx, serverStopCtx := context.WithCancel(context.Background())

	sig := make(chan os.Signal, 1)
	signal.Notify(
		sig,
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)

	go func() {
		<-sig
		// Shutdown signal with grace period of 30 seconds
		shutdownCtx, cancelShutdown := context.WithTimeout(serverCtx, 30*time.Second)
		defer cancelShutdown()

		go func() {
			<-shutdownCtx.Done()
			if shutdownCtx.Err() == context.DeadlineExceeded {
				s.logger.Error("Gracefull shutdown timeout")
				os.Exit(1)
			}
		}()

		// Trigger graceful shutdown
		err := s.httpServer.Shutdown(shutdownCtx)
		if err != nil {
			s.logger.Error("failed to shutdown server", slog.Any("error", err))
			os.Exit(1)
		}
		serverStopCtx()
	}()

	s.logger.Info("starting static file server",
		slog.String("address", addr),
		slog.String("root", s.config.RootDir),
		slog.Bool("gzip", s.config.EnableGzip),
		slog.Bool("cors", s.config.EnableCORS))

	// start server
	err := s.httpServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server failed to start: %w", err)
	}
	<-serverCtx.Done()
	s.logger.Info("server stopped gracefully")
	return nil
}

// Stop gracefully stops the server
func (s *Server) Stop() error {
	if s.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		return s.httpServer.Shutdown(ctx)
	}

	return nil
}

// healthCheck handles health check requests
func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","service":"muhiserve"}`))
}

// cacheStats returns cache statistics
func (s *Server) cacheStats(w http.ResponseWriter, r *http.Request) {
	stats := s.staticHandler.CacheStats()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w,
		`{"items":%d,"memory_usage_bytes":%d}`,
		stats["size"],
		stats["memory_usage"])
}

// clearCache clears the entire cache
func (s *Server) clearCache(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.staticHandler.ClearCache()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"Cache cleared successfully"}`))
}
