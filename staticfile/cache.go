package staticfile

import (
	"sync"
	"time"
)

// CacheItem represents a cached file
type CacheItem struct {
	Data         []byte
	ContentType  string
	LastModified time.Time
	ETag         string
	Size         int64
	LastUsed     time.Time
}

// FileCache implements an in-memory LRU cache for static files
type FileCache struct {
	mu       sync.RWMutex
	items    map[string]*CacheItem
	maxSize  int64
	currSize int64
}

// NewFileCache creates a new FileCache
func NewFileCache(maxSize int64) *FileCache {
	cache := &FileCache{
		items:   make(map[string]*CacheItem),
		maxSize: maxSize,
	}

	// Start cleanup goroutine
	go cache.periodicCleanup(5 * time.Minute)

	return cache
}

// Get retrieves a file from cache
func (fc *FileCache) Get(path string) (*CacheItem, bool) {
	fc.mu.RLock()
	defer fc.mu.RUnlock()

	item, exists := fc.items[path]
	if exists {
		item.LastUsed = time.Now()
	}
	return item, exists
}

// Set stores a file in cache
func (fc *FileCache) Set(path string, item *CacheItem) {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	// Remove old item if exists
	if oldItem, exists := fc.items[path]; exists {
		fc.currSize -= oldItem.Size
	}

	// Check if we need to evict items
	for fc.currSize+item.Size > fc.maxSize && len(fc.items) > 0 {
		fc.evictOldest()
	}

	item.LastUsed = time.Now()
	fc.items[path] = item
	fc.currSize += item.Size
}

// Invalidate removes a file from cache
func (fc *FileCache) Invalidate(path string) {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	if item, exists := fc.items[path]; exists {
		fc.currSize -= item.Size
		delete(fc.items, path)
	}
}

// Clear removes all items from cache
func (fc *FileCache) Clear() {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	fc.items = make(map[string]*CacheItem)
	fc.currSize = 0
}

// Size returns the current number of items in cache
func (fc *FileCache) Size() int {
	fc.mu.RLock()
	defer fc.mu.RUnlock()
	return len(fc.items)
}

// MemoryUsage returns the current memory usage in bytes
func (fc *FileCache) MemoryUsage() int64 {
	fc.mu.RLock()
	defer fc.mu.RUnlock()
	return fc.currSize
}

// evictOldest removes the least recently used item
func (fc *FileCache) evictOldest() {
	var oldestPath string
	var oldestTime time.Time

	for path, item := range fc.items {
		if oldestPath == "" || item.LastUsed.Before(oldestTime) {
			oldestPath = path
			oldestTime = item.LastUsed
		}
	}

	if oldestPath != "" {
		item := fc.items[oldestPath]
		fc.currSize -= item.Size
		delete(fc.items, oldestPath)
	}
}

// periodicCleanup removes unused items periodically
func (fc *FileCache) periodicCleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		fc.mu.Lock()
		cutoff := time.Now().Add(-1 * time.Hour)
		for path, item := range fc.items {
			if item.LastUsed.Before(cutoff) {
				fc.currSize -= item.Size
				delete(fc.items, path)
			}
		}
		fc.mu.Unlock()
	}
}
