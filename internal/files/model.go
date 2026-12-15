package files

import (
	"time"
)

const MaxBytes = 5 << 20

type File struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	DocType     string    `json:"doc_type"`
	Source      string    `json:"source"`
	Hospital    string    `json:"hospital"`
	ContentType string    `json:"content_type"`
	SizeBytes   int64     `json:"size_bytes"`
	CreatedAt   time.Time `json:"created_at"`
}

type Upload struct {
	Title   string
	DocType string
	Data    []byte
}

type Download struct {
	Title       string
	ContentType string
	Data        []byte
}

type Doctor struct {
	ID         string
	FacilityID string
}
