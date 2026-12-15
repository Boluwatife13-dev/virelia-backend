package files

import (
	"context"

	"github.com/jackc/pgx/v5"

	"virelia/internal/platform/httpx"
)

const hide = `
	UPDATE patient_files f
	SET deleted_at = now()
	FROM patients p
	WHERE f.id::text = $1
	AND p.id = f.patient_id
	AND p.user_id = $2
	AND f.source = 'patient'
	AND f.deleted_at IS NULL`

const dropData = `
	DELETE FROM file_contents
	WHERE file_id::text = $1`

func (s *Service) DeleteMine(
	ctx context.Context,
	userID, fileID string,
) error {
	return pgx.BeginFunc(ctx, s.repo.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, hide, fileID, userID)
		if err != nil {
			return err
		}

		if tag.RowsAffected() == 0 {
			return httpx.ErrFileNotFound
		}

		_, err = tx.Exec(ctx, dropData, fileID)

		return err
	})
}
