package staticfile

import (
	"crypto/sha1"
	"fmt"
	"io"
	"os"
	"time"
)

// GenerateETag creates an ETag based on file modification time and size
func GenerateETag(modTime time.Time, size int64) string {
	h := sha1.New()
	io.WriteString(h, modTime.UTC().Format(time.RFC3339Nano))
	io.WriteString(h, fmt.Sprintf("%d", size))
	return fmt.Sprintf(`"%x"`, h.Sum(nil))
}

// WeakETag creates a weak ETag
func WeakETag(etag string) string {
	return "W/" + etag
}

// GenerateFileETag creates an ETag from a file's stats
func GenerateFileETag(info os.FileInfo) string {
	return GenerateETag(info.ModTime(), info.Size())
}
