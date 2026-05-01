package staticfile

import (
	"testing"
)

// func TestStaticFileHandler_ServeFile(t *testing.T) {
// 	// Setup test directory
// 	tmpDir := t.TempDir()
//
// 	// Create test files
// 	testFiles := map[string]string{
// 		"index.html": "<html><body>Test</body></html>",
// 		"style.css":  "body { color: red; }",
// 		"script.js":  "console.log('test');",
// 		"data.json":  `{"key": "value"}`,
// 		".hidden":    "hidden file",
// 	}
//
// 	for name, content := range testFiles {
// 		path := filepath.Join(tmpDir, name)
// 		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
// 			t.Fatal(err)
// 		}
// 	}
//
// 	// Create subdirectory
// 	subDir := filepath.Join(tmpDir, "subdir")
// 	os.MkdirAll(subDir, 0755)
// 	os.WriteFile(filepath.Join(subDir, "index.html"), []byte("subdir index"), 0644)
//
// 	cfg := &config.Config{
// 		RootDir:     tmpDir,
// 		IndexFiles:  []string{"index.html", "index.htm"},
// 		CacheMaxAge: 24 * time.Hour,
// 	}
//
// 	handler := NewStaticFileHandler(cfg)
//
// 	tests := []struct {
// 		name           string
// 		path           string
// 		expectedStatus int
// 		expectedType   string
// 		expectedBody   string
// 		headers        map[string]string
// 	}{
// 		{
// 			name:           "Serve index.html at root",
// 			path:           "/",
// 			expectedStatus: http.StatusOK,
// 			expectedType:   "text/html; charset=utf-8",
// 			expectedBody:   "<html><body>Test</body></html>",
// 		},
// 		{
// 			name:           "Serve CSS file",
// 			path:           "/style.css",
// 			expectedStatus: http.StatusOK,
// 			expectedType:   "text/css; charset=utf-8",
// 			expectedBody:   "body { color: red; }",
// 		},
// 		{
// 			name:           "Serve JavaScript file",
// 			path:           "/script.js",
// 			expectedStatus: http.StatusOK,
// 			expectedType:   "application/javascript; charset=utf-8",
// 			expectedBody:   "console.log('test');",
// 		},
// 		{
// 			name:           "Serve JSON file",
// 			path:           "/data.json",
// 			expectedStatus: http.StatusOK,
// 			expectedType:   "application/json; charset=utf-8",
// 			expectedBody:   `{"key": "value"}`,
// 		},
// 		{
// 			name:           "Serve index in subdirectory",
// 			path:           "/subdir/",
// 			expectedStatus: http.StatusOK,
// 			expectedType:   "text/html; charset=utf-8",
// 			expectedBody:   "subdir index",
// 		},
// 		{
// 			name:           "404 for non-existent file",
// 			path:           "/nonexistent.txt",
// 			expectedStatus: http.StatusNotFound,
// 		},
// 		{
// 			name:           "403 for directory traversal",
// 			path:           "/../../../etc/passwd",
// 			expectedStatus: http.StatusForbidden,
// 		},
// 		{
// 			name:           "304 Not Modified with If-None-Match",
// 			path:           "/style.css",
// 			expectedStatus: http.StatusNotModified,
// 			headers:        map[string]string{},
// 		},
// 	}
//
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
//
// 			if tt.headers != nil {
// 				for k, v := range tt.headers {
// 					req.Header.Set(k, v)
// 				}
// 			}
//
// 			// For 304 test, first request to get ETag
// 			if tt.expectedStatus == http.StatusNotModified {
// 				firstReq := httptest.NewRequest(http.MethodGet, tt.path, nil)
// 				firstRec := httptest.NewRecorder()
// 				handler.ServeHTTP(firstRec, firstReq)
//
// 				etag := firstRec.Header().Get("ETag")
// 				if etag != "" {
// 					req.Header.Set("If-None-Match", etag)
// 				}
// 			}
//
// 			rec := httptest.NewRecorder()
// 			handler.ServeHTTP(rec, req)
//
// 			if rec.Code != tt.expectedStatus {
// 				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rec.Code)
// 			}
//
// 			if tt.expectedType != "" {
// 				contentType := rec.Header().Get("Content-Type")
// 				if contentType != tt.expectedType {
// 					t.Errorf("Expected Content-Type %s, got %s", tt.expectedType, contentType)
// 				}
// 			}
//
// 			if tt.expectedBody != "" && rec.Code == http.StatusOK {
// 				if body := rec.Body.String(); body != tt.expectedBody {
// 					t.Errorf("Expected body %s, got %s", tt.expectedBody, body)
// 				}
// 			}
//
// 			// Check cache-related headers
// 			if rec.Code == http.StatusOK {
// 				if rec.Header().Get("ETag") == "" {
// 					t.Error("ETag header not set")
// 				}
// 				if rec.Header().Get("Cache-Control") == "" {
// 					t.Error("Cache-Control header not set")
// 				}
// 			}
// 		})
// 	}
// }

func TestFileCache(t *testing.T) {
	cache := NewFileCache(1000) // small cache for testing

	item := &CacheItem{
		Data:        []byte("test data"),
		ContentType: "text/plain",
		Size:        9,
	}

	cache.Set("./test.txt", item)

	retrived, ok := cache.Get("./test.txt")
	if !ok {
		t.Error("Expected cache hit")
	}
	if string(retrived.Data) != "test data" {
		t.Error("Cache returned wrong data")
	}

	// Test cache miss
	_, ok = cache.Get("/missing.txt")
	if ok {
		t.Error("Expected cache miss")
	}

	// Test cache eviction
	largeItem := &CacheItem{
		Data: make([]byte, 1000),
		Size: 1000,
	}
	cache.Set("/large.bin", largeItem)

	// Small item should be evicted
	_, ok = cache.Get("/test.txt")
	if ok {
		t.Error("Expected item to be evicted")
	}

	// Test Invalidate
	cache.Set("/test.txt", item)
	cache.Invalidate("/test.txt")
	_, ok = cache.Get("/test.txt")
	if ok {
		t.Error("Expected item to be invalidated")
	}

	// Test Clear
	cache.Set("/test1.txt", item)
	cache.Set("/test2.txt", item)
	cache.Clear()

	if cache.Size() != 0 {
		t.Error("Cache should be empty after clear")
	}
}
