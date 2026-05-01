package main

import (
	"flag"
	"log/slog"
	"muhiserve/config"
	"muhiserve/server"
	"os"
)

func main() {
	var (
		port       = flag.Int("port", 8080, "Port to listen on")
		host       = flag.String("host", "0.0.0.0", "Host to bind to")
		rootDir    = flag.String("root", "./www", "Root directory for static files")
		configFile = flag.String("config", "", "Path to configuration file")
	)

	flag.Parse()

	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	cfg := config.DefaultConfig()

	// Override with command line flags
	if *port > 0 && *port != 8080 {
		cfg.Port = *port
	}

	if *host != "0.0.0.0" {
		cfg.Host = *host
	}

	if *rootDir != "./www" {
		cfg.RootDir = *rootDir
	}

	// Load config file if specified
	if *configFile != "" {
		// TODO: need to implement config file loading if needed
		logger.Warn("Config file is not implemented yet", slog.String("file", *configFile))
	}

	// Validate root directory exists
	if _, err := os.Stat(cfg.RootDir); os.IsNotExist(err) {
		logger.Error("Root directory does not exist", slog.String("directory", cfg.RootDir))
	}

	srv := server.New(cfg, logger)
	handler := srv.SetupRoutes()

	if err := srv.Start(handler); err != nil {
		logger.Error("failed to start", slog.Any("error", err))
	}
}
