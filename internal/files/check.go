package files

import "net/http"

var allowed = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
}

func check(data []byte) (string, error) {
	if len(data) == 0 {
		return "", ErrEmpty
	}

	if len(data) > MaxBytes {
		return "", ErrTooBig
	}

	kind := http.DetectContentType(data)

	if _, ok := allowed[kind]; !ok {
		return "", ErrBadType
	}

	return kind, nil
}
