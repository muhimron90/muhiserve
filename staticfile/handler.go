// Package staticfile
package staticfile

import (
	"context"
	"fmt"
	"io"
	"muhiserve/config"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// StaticFileHandler handles serving static files with caching and optimization
type StaticFileHandler struct {
	rootDir     string
	indexFiles  []string
	cache       *FileCache
	cacheMaxAge time.Duration
	mu          sync.RWMutex
	fileWatcher map[string]time.Time // Tracks file modification times for cache validation
}

// Context key type for request-scoped values
type contextKey string

const (
	// RequestStartTimeKey is the context key for request start time
	RequestStartTimeKey contextKey = "request_start_time"
	// CacheHitKey indicates if the request was served from cache
	CacheHitKey contextKey = "cache_hit"
)

// NewStaticFileHandler creates a new static file handler
func NewStaticFileHandler(cfg *config.Config) *StaticFileHandler {
	return &StaticFileHandler{
		rootDir:     cfg.RootDir,
		indexFiles:  cfg.IndexFiles,
		cache:       NewFileCache(cfg.MaxCacheSize),
		cacheMaxAge: cfg.CacheMaxAge,
		fileWatcher: make(map[string]time.Time),
	}
}

// ServeHTTP implements http.Handler interface
func (h *StaticFileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Add request start time to context
	ctx = context.WithValue(ctx, RequestStartTimeKey, time.Now())
	*r = *r.WithContext(ctx)

	// Clean the URL path
	urlPath := path.Clean(r.URL.Path)

	// Prevent directory traversal attacks
	if strings.Contains(urlPath, "..") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Build the full file path
	filePath := filepath.Join(h.rootDir, urlPath)

	// Check if it's a directory
	info, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Not Found", http.StatusNotFound)
		} else {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}

	if info.IsDir() {
		// Try to serve index files for directory
		served := false
		for _, indexFile := range h.indexFiles {
			indexPath := filepath.Join(filePath, indexFile)
			if _, err := os.Stat(indexPath); err == nil {
				filePath = indexPath
				info, _ = os.Stat(filePath)
				served = true
				break
			}
		}

		if !served {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}
	}

	// Try to serve from cache first
	if cachedItem, ok := h.cache.Get(filePath); ok {
		// Validate cache with file modification time
		if currentInfo, err := os.Stat(filePath); err == nil {
			if currentInfo.ModTime().Equal(cachedItem.LastModified) {
				// Serve from cache
				h.serveFromCache(w, r, cachedItem)
				ctx = context.WithValue(ctx, CacheHitKey, true)
				*r = *r.WithContext(ctx)
				return
			}
			// File has been modified, invalidate cache
			h.cache.Invalidate(filePath)
		}
	}

	// Serve from filesystem
	h.serveFile(w, r, filePath, info)
}

// serveFromCache serves a cached file
func (h *StaticFileHandler) serveFromCache(w http.ResponseWriter, r *http.Request, item *CacheItem) {
	w.Header().Set("Content-Type", item.ContentType)
	w.Header().Set("ETag", item.ETag)
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", int(h.cacheMaxAge.Seconds())))
	w.Header().Set("X-Cache", "HIT")

	// Check If-None-Match header for conditional request
	if match := r.Header.Get("If-None-Match"); match != "" {
		if match == item.ETag || match == "W/"+item.ETag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}

	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(item.Data)))
	w.WriteHeader(http.StatusOK)
	w.Write(item.Data)
}

// serveFile serves a file from the filesystem
func (h *StaticFileHandler) serveFile(w http.ResponseWriter, r *http.Request, filePath string, info os.FileInfo) {
	// Set headers
	contentType := ContentTypeByExtension(filePath)
	etag := GenerateFileETag(info)

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", int(h.cacheMaxAge.Seconds())))
	w.Header().Set("X-Cache", "MISS")

	// Check If-None-Match header
	if match := r.Header.Get("If-None-Match"); match != "" {
		if match == etag || match == "W/"+etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}

	// Check If-Modified-Since header
	if modSince := r.Header.Get("If-Modified-Since"); modSince != "" {
		if t, err := time.Parse(http.TimeFormat, modSince); err == nil {
			if info.ModTime().Before(t.Add(1 * time.Second)) {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
	}

	// Open and read file
	file, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Read file content for caching (for files smaller than 10MB)
	var content []byte
	if info.Size() <= 10*1024*1024 {
		content, err = io.ReadAll(file)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Cache the file
		h.cache.Set(filePath, &CacheItem{
			Data:         content,
			ContentType:  contentType,
			LastModified: info.ModTime(),
			ETag:         etag,
			Size:         info.Size(),
		})

		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(content)))
		w.WriteHeader(http.StatusOK)
		w.Write(content)
	} else {
		// For large files, stream directly
		w.Header().Set("Content-Length", fmt.Sprintf("%d", info.Size()))
		w.WriteHeader(http.StatusOK)
		io.Copy(w, file)
	}
}

// InvalidateCache invalidates the cache for a specific file
func (h *StaticFileHandler) InvalidateCache(filePath string) {
	fullPath := filepath.Join(h.rootDir, filePath)
	h.cache.Invalidate(fullPath)
}

// ClearCache clears the entire cache
func (h *StaticFileHandler) ClearCache() {
	h.cache.Clear()
}

// CacheStats returns cache statistics
func (h *StaticFileHandler) CacheStats() map[string]interface{} {
	return map[string]interface{}{
		"size":         h.cache.Size(),
		"memory_usage": h.cache.MemoryUsage(),
	}
}
