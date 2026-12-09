package utils

import (
	"net/http"
	"strings"
)

// MaxUploadBytes is the per-file upload limit (NFR-S4: 10 MB).
const MaxUploadBytes int64 = 10 * 1024 * 1024

var allowedUploads = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
}

// DetectUpload decides what a file really is by looking at its bytes, never at the file
// name or the client's Content-Type header (so a renamed .exe is rejected, NFR-S4).
// It returns the MIME type and a safe extension, or ok=false when the type is not allowed.
func DetectUpload(data []byte) (mime, ext string, ok bool) {
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	mime = strings.SplitN(http.DetectContentType(head), ";", 2)[0]
	ext, ok = allowedUploads[mime]
	return mime, ext, ok
}

// IsImage reports whether the MIME type is an image we accept (covers must be images).
func IsImage(mime string) bool { return strings.HasPrefix(mime, "image/") }
