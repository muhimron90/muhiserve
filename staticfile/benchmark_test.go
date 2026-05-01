package staticfile

import "testing"

func BenchmarkFileCache(b *testing.B) {
	cache := NewFileCache(1024 * 1024 * 100) // 100MB

	item := &CacheItem{
		Data:        generateContent(1024),
		ContentType: "text/plain",
		Size:        1024,
	}

	cache.Set("/test.txt", item)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		cache.Get("/test.txt")
	}
}

func generateContent(size int) []byte {
	content := make([]byte, size)
	for i := range content {
		content[i] = byte('A' + (i % 26))
	}
	return content
}
