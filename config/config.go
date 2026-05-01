// Package config
package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the server
type Config struct {
	// Server settings
	Host           string
	Port           int
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
	MaxHeaderBytes int

	// Static file settings
	RootDir       string
	IndexFiles    []string
	CacheMaxAge   time.Duration
	EnableGzip    bool
	EnableCORS    bool
	EnableLogging bool
	MaxCacheSize  int64
}

// DefaultConfig returns a Config with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Host:           getEnv("HOST", "0.0.0.0"),
		Port:           getEnvAsInt("PORT", 8080),
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1mb
		RootDir:        getEnv("ROOT_DIR", "./www"),
		IndexFiles:     []string{"index.html", "index.htm"},
		CacheMaxAge:    getEnvAsDuration("CACHE_MAX_AGE", 24*time.Hour),
		EnableGzip:     true,
		EnableCORS:     getEnv("ENABLE_CORS", "true") == "true",
		EnableLogging:  true,
		MaxCacheSize:   1024 * 1024 * 1024, // 100mb
	}
}

func getEnv(key, defaultValue string) string {
	if str, ok := os.LookupEnv(key); ok {
		return str
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if str, ok := os.LookupEnv(key); ok {
		if value, err := strconv.ParseInt(str, 10, 64); err == nil {
			return int(value)
		}
		return defaultValue
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if str, ok := os.LookupEnv(key); ok {
		if value, err := time.ParseDuration(str); err == nil {
			return value
		}
		return defaultValue
	}
	return defaultValue
}
