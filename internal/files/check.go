package files

import (
	"net/http"

	"virelia/internal/platform/httpx"
)

var allowed = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
}

func check(data []byte) (string, error) {
	if len(data) == 0 {
		return "", httpx.ErrFileEmpty
	}

	if len(data) > MaxBytes {
		return "", httpx.ErrFileTooBig
	}

	kind := http.DetectContentType(data)

	if _, ok := allowed[kind]; !ok {
		return "", httpx.ErrFileType
	}

	return kind, nil
}
