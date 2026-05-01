package staticfile

import (
	"mime"
	"path/filepath"
	"strings"
)

// MIME type mappings for common static files
var customMIMETypes = map[string]string{
	".js":    "application/javascript; charset=utf-8",
	".mjs":   "application/javascript; charset=utf-8",
	".json":  "application/json; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".html":  "text/html; charset=utf-8",
	".htm":   "text/html; charset=utf-8",
	".xml":   "application/xml; charset=utf-8",
	".svg":   "image/svg+xml",
	".webp":  "image/webp",
	".ico":   "image/x-icon",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".txt":   "text/plain; charset=utf-8",
	".pdf":   "application/pdf",
	".zip":   "application/zip",
	".gz":    "application/gzip",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".ttf":   "font/ttf",
	".eot":   "application/vnd.ms-fontobject",
	".otf":   "font/otf",
}

func init() {
	// Register custom MIME types
	for ext, mimeType := range customMIMETypes {
		if err := mime.AddExtensionType(ext, mimeType); err != nil {
			panic("Failed to register MIME type: " + err.Error())
		}
	}
}

// ContentTypeByExtension returns the MIME type for a given file extension
func ContentTypeByExtension(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if mimeType, ok := customMIMETypes[ext]; ok {
		return mimeType
	}

	// Use Go's built-in MIME type detection
	if mimeType := mime.TypeByExtension(ext); mimeType != "" {
		return mimeType
	}

	return "application/octet-stream"
}
