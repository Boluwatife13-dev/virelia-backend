package files

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"virelia/internal/platform/httpx"
)

func saveData(
	ctx context.Context,
	tx pgx.Tx,
	fileID string,
	data []byte,
) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO file_contents (file_id, data) VALUES ($1, $2)`,
		fileID, data,
	)

	return err
}

func loadData(
	ctx context.Context,
	db *pgxpool.Pool,
	fileID string,
) ([]byte, error) {
	var data []byte

	err := db.QueryRow(ctx,
		`SELECT data FROM file_contents WHERE file_id = $1`,
		fileID,
	).Scan(&data)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrFileNotFound
	}

	return data, err
}
