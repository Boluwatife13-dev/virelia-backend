package files

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"virelia/internal/platform/httpx"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db}
}

const listFiles = `
	SELECT
		f.id, f.title, f.doc_type, f.source,
		COALESCE(h.name, ''),
		f.content_type, f.size_bytes, f.created_at
	FROM patient_files f
	LEFT JOIN facilities h ON h.id = f.facility_id
	WHERE f.patient_id = $1
	AND f.deleted_at IS NULL
	ORDER BY f.created_at DESC
	LIMIT 200`

func (r *Repository) list(
	ctx context.Context,
	patientID string,
) ([]File, error) {
	rows, _ := r.db.Query(ctx, listFiles, patientID)

	return pgx.CollectRows(rows, pgx.RowToStructByPos[File])
}

type meta struct {
	patientID   string
	title       string
	contentType string
}

const fileMeta = `
	SELECT patient_id, title, content_type
	FROM patient_files
	WHERE id::text = $1
	AND deleted_at IS NULL`

func (r *Repository) meta(
	ctx context.Context,
	fileID string,
) (meta, error) {
	var m meta

	err := r.db.QueryRow(ctx, fileMeta, fileID).
		Scan(&m.patientID, &m.title, &m.contentType)

	if errors.Is(err, pgx.ErrNoRows) {
		return m, httpx.ErrFileNotFound
	}

	return m, err
}
