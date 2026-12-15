package transfers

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

const transferColumns = `
	SELECT t.id, t.status,
		p.first_name || ' ' || p.last_name, p.network_id,
		hf.name, rf.name,
		t.appointment_id::text, t.respond_by,
		t.decline_reason, t.created_at
	FROM transfers t
	JOIN patients p ON p.id = t.patient_id
	JOIN facilities hf ON hf.id = t.holding_facility_id
	JOIN facilities rf ON rf.id = t.requesting_facility_id`

func (r *Repository) list(
	ctx context.Context,
	where string,
	args ...any,
) ([]Transfer, error) {
	sql := transferColumns + " WHERE " + where +
		" ORDER BY t.created_at DESC LIMIT 100"

	rows, _ := r.db.Query(ctx, sql, args...)

	return pgx.CollectRows(rows, pgx.RowToStructByPos[Transfer])
}

func (r *Repository) patientOf(
	ctx context.Context,
	userID string,
) (string, error) {
	var id string

	err := r.db.QueryRow(ctx,
		`SELECT id FROM patients WHERE user_id = $1`, userID,
	).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", httpx.ErrPatientNotFound
	}

	return id, err
}
