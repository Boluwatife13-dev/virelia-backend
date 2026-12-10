package facilities

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	ErrBadDocument = errors.New("upload a PDF, JPG or PNG under 5 MB")
	ErrClosed      = errors.New("this application is no longer open")
	ErrNoDocument  = errors.New("document not found")
)

const maxDocBytes = 5 << 20

var docTypes = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
}

type Document struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	FileName  string    `json:"file_name"`
	MimeType  string    `json:"mime_type"`
	Size      int       `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}

type Upload struct {
	Kind     string
	FileName string
	MimeType string
	Data     []byte
}

func (s *Service) AddDocument(
	ctx context.Context,
	code string,
	up Upload,
) error {
	if !docTypes[up.MimeType] || len(up.Data) > maxDocBytes {
		return ErrBadDocument
	}

	id, t, err := s.repo.FindByTracking(ctx, code)
	if err != nil {
		return err
	}

	if t.Status != "pending" && t.Status != "checked" {
		return ErrClosed
	}

	return s.repo.SaveDocument(ctx, id, up)
}

func (r *Repository) SaveDocument(
	ctx context.Context,
	facilityID string,
	up Upload,
) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO facility_documents (
		  facility_id, kind, file_name,
		  mime_type, size_bytes, content
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (facility_id, kind) DO UPDATE SET
		  file_name = EXCLUDED.file_name,
		  mime_type = EXCLUDED.mime_type,
		  size_bytes = EXCLUDED.size_bytes,
		  content = EXCLUDED.content,
		  created_at = now()`,
		facilityID, up.Kind, up.FileName,
		up.MimeType, len(up.Data), up.Data,
	)

	return err
}

func (r *Repository) Documents(
	ctx context.Context,
	facilityID string,
) ([]Document, error) {
	rows, _ := r.db.Query(ctx, `
		SELECT id, kind, file_name, mime_type,
		       size_bytes, created_at
		FROM facility_documents
		WHERE facility_id::text = $1
		ORDER BY kind`, facilityID)

	return pgx.CollectRows(rows, pgx.RowToStructByPos[Document])
}

func (r *Repository) DocumentFile(
	ctx context.Context,
	facilityID, docID string,
) (*Document, []byte, error) {
	var d Document
	var data []byte

	err := r.db.QueryRow(ctx, `
		SELECT id, kind, file_name, mime_type,
		       size_bytes, created_at, content
		FROM facility_documents
		WHERE facility_id::text = $1 AND id::text = $2`,
		facilityID, docID,
	).Scan(
		&d.ID, &d.Kind, &d.FileName, &d.MimeType,
		&d.Size, &d.CreatedAt, &data,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrNoDocument
	}

	return &d, data, err
}